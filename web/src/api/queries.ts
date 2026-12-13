import { useEffect, useMemo } from 'react'
import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
  type UseQueryResult,
} from '@tanstack/react-query'
import { api } from './client'
import type {
  Classify,
  ComponentRef,
  Contents,
  Details,
  DrawingRef,
  Item,
  Location,
  Meta,
  PhysicalProperties,
  Pin,
  Thumbnail,
} from './types'

// Data fetched here is effectively static for a browsing session, so cache
// generously and don't refetch on window focus. enabled flags gate queries on
// the required ids being present.
const STALE = 5 * 60 * 1000

export const useMeta = (): UseQueryResult<Meta> =>
  useQuery({ queryKey: ['meta'], queryFn: api.meta, staleTime: Infinity })

// useSetPort persists a new listen port and triggers a server restart. There's
// nothing to invalidate — the server rebinds and the caller reconnects on the
// new port.
export const useSetPort = () =>
  useMutation({ mutationFn: (port: number) => api.setPort(port) })

export const useHubs = (): UseQueryResult<Item[]> =>
  useQuery({ queryKey: ['hubs'], queryFn: api.hubs, staleTime: STALE })

export const useProjects = (hubId: string | null): UseQueryResult<Item[]> =>
  useQuery({
    queryKey: ['projects', hubId],
    queryFn: () => api.projects(hubId!),
    enabled: !!hubId,
    staleTime: STALE,
  })

export const useProjectContents = (
  projectId: string | null,
): UseQueryResult<Contents> =>
  useQuery({
    queryKey: ['projectContents', projectId],
    queryFn: () => api.projectContents(projectId!),
    enabled: !!projectId,
    staleTime: STALE,
  })

export const useFolderContents = (
  hubId: string | null,
  folderId: string | null,
): UseQueryResult<Item[]> =>
  useQuery({
    queryKey: ['folderContents', hubId, folderId],
    queryFn: () => api.folderContents(hubId!, folderId!),
    enabled: !!hubId && !!folderId,
    staleTime: STALE,
  })

export const useItemDetails = (
  hubId: string | null,
  itemId: string | null,
): UseQueryResult<Details> =>
  useQuery({
    queryKey: ['details', hubId, itemId],
    queryFn: () => api.itemDetails(hubId!, itemId!),
    enabled: !!hubId && !!itemId,
    staleTime: STALE,
  })

// useClassification tags a container's designs as assembly or part, a page of
// up to 50 designs per request, and learns each design's root model id along
// the way. Pages are fetched one after another until the container is done;
// the server runs them as background work, so they yield to navigation when
// the minute's APS query points run low. Returns a map keyed by item id.
export const useClassification = (
  hubId: string | null,
  containerId: string | null,
  isProject: boolean,
): Map<string, Classify> => {
  const q = useInfiniteQuery({
    queryKey: ['classify', hubId, containerId, isProject],
    queryFn: ({ pageParam }) =>
      api.classify({ hubId: hubId!, containerId: containerId!, isProject, cursor: pageParam }),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.next || undefined,
    enabled: !!hubId && !!containerId,
    staleTime: Infinity,
    retry: 1,
  })

  const { hasNextPage, isFetchingNextPage, isError, fetchNextPage } = q
  useEffect(() => {
    if (hasNextPage && !isFetchingNextPage && !isError) void fetchNextPage()
  }, [hasNextPage, isFetchingNextPage, isError, fetchNextPage])

  return useMemo(() => {
    const m = new Map<string, Classify>()
    for (const page of q.data?.pages ?? []) {
      for (const row of page.rows) m.set(row.itemId, row)
    }
    return m
  }, [q.data])
}

// useThumbnail fetches a design model's thumbnail. APS generates it
// asynchronously, so the first response may be PENDING with no URL; poll every
// 2s until the status settles on SUCCESS or FAILED.
export const useThumbnail = (
  modelId: string | undefined,
  enabled: boolean,
): UseQueryResult<Thumbnail> =>
  useQuery({
    queryKey: ['thumbnail', modelId],
    queryFn: () => api.thumbnail(modelId!),
    enabled: enabled && !!modelId,
    staleTime: Infinity,
    refetchInterval: (q) => {
      const s = q.state.data?.status
      return s === 'SUCCESS' || s === 'FAILED' ? false : 2000
    },
  })

// useProperties fetches a design model's physical (mass) properties.
// Like thumbnails, generation is async, so poll every 2s until the status is
// COMPLETED/FAILED — capped at ~15 polls so a stuck computation doesn't poll
// forever.
export const useProperties = (
  modelId: string | undefined,
  enabled: boolean,
): UseQueryResult<PhysicalProperties> =>
  useQuery({
    queryKey: ['properties', modelId],
    queryFn: () => api.properties(modelId!),
    enabled: enabled && !!modelId,
    staleTime: Infinity,
    refetchInterval: (q) => {
      const s = q.state.data?.status
      if (s === 'COMPLETED' || s === 'FAILED') return false
      if (q.state.dataUpdateCount >= 15) return false
      return 2000
    },
  })

export const useUses = (args: {
  modelId?: string
  hubId?: string
  drawingItemId?: string
  enabled: boolean
}): UseQueryResult<ComponentRef[]> =>
  useQuery({
    queryKey: ['uses', args.modelId, args.hubId, args.drawingItemId],
    queryFn: () =>
      api.uses({ modelId: args.modelId, hubId: args.hubId, drawingItemId: args.drawingItemId }),
    enabled: args.enabled,
    staleTime: STALE,
  })

export const useWhereUsed = (
  hubId: string | null,
  itemId: string | undefined,
  enabled: boolean,
): UseQueryResult<ComponentRef[]> =>
  useQuery({
    queryKey: ['whereUsed', hubId, itemId],
    queryFn: () => api.whereUsed(hubId!, itemId!),
    enabled: enabled && !!hubId && !!itemId,
    staleTime: STALE,
  })

export const useDrawings = (
  hubId: string | null,
  designItemId: string | undefined,
  enabled: boolean,
): UseQueryResult<DrawingRef[]> =>
  useQuery({
    queryKey: ['drawings', hubId, designItemId],
    queryFn: () => api.drawings(hubId!, designItemId!),
    enabled: enabled && !!hubId && !!designItemId,
    staleTime: STALE,
  })

export const useItemLocation = (
  hubId: string | null,
  itemId: string | undefined,
  enabled: boolean,
): UseQueryResult<Location> =>
  useQuery({
    queryKey: ['location', hubId, itemId],
    queryFn: () => api.itemLocation(hubId!, itemId!),
    enabled: enabled && !!hubId && !!itemId,
    staleTime: STALE,
  })

export const usePins = (hubId: string | null): UseQueryResult<Pin[]> =>
  useQuery({
    queryKey: ['pins', hubId],
    queryFn: () => api.pins(hubId!),
    enabled: !!hubId,
    staleTime: STALE,
  })

export function usePinMutations(hubId: string | null) {
  const qc = useQueryClient()
  const invalidate = () => qc.invalidateQueries({ queryKey: ['pins', hubId] })

  const add = useMutation({
    mutationFn: (pin: Partial<Pin>) => api.addPin(hubId!, pin),
    onSuccess: (pins) => {
      qc.setQueryData(['pins', hubId], pins)
      void invalidate()
    },
  })
  const remove = useMutation({
    mutationFn: (id: string) => api.removePin(hubId!, id),
    onSuccess: (pins) => {
      qc.setQueryData(['pins', hubId], pins)
      void invalidate()
    },
  })
  return { add, remove }
}

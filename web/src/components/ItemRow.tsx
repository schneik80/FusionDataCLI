import { FontAwesomeIcon } from '@fortawesome/react-fontawesome'
import { faStar } from '@fortawesome/free-solid-svg-icons'
import {
  Box,
  IconButton,
  ListItem,
  ListItemButton,
  ListItemIcon,
  Tooltip,
  Typography,
} from '@mui/material'
import type { Item } from '../api/types'
import { isPinnable } from '../state/pins'
import { iconForItem, typeTag } from './icons'

interface ItemRowProps {
  item: Item
  selected: boolean
  onClick: () => void
  pinned: boolean
  onTogglePin?: (item: Item) => void
}

export function ItemRow({
  item,
  selected,
  onClick,
  pinned,
  onTogglePin,
}: ItemRowProps) {
  // A design's assembly/part subtype arrives on the item once its container's
  // classification page lands (see ContentsColumn); until then it shows the
  // generic design icon.
  const display = item

  const tag = typeTag(display)
  const showStar = !!onTogglePin && isPinnable(item.kind)

  return (
    <ListItem
      disablePadding
      secondaryAction={
        showStar ? (
          <Tooltip title={pinned ? 'Unpin' : 'Pin'}>
            <IconButton
              edge="end"
              size="small"
              onClick={(e) => {
                e.stopPropagation()
                onTogglePin?.(item)
              }}
              sx={{ color: pinned ? 'primary.main' : 'text.disabled' }}
            >
              <FontAwesomeIcon icon={faStar} style={{ fontSize: 13 }} />
            </IconButton>
          </Tooltip>
        ) : undefined
      }
    >
      <ListItemButton selected={selected} onClick={onClick} sx={{ pr: showStar ? 5 : 1.5 }}>
        <ListItemIcon sx={{ minWidth: 30, color: selected ? 'primary.main' : 'text.secondary' }}>
          <FontAwesomeIcon icon={iconForItem(display)} style={{ fontSize: 15 }} />
        </ListItemIcon>
        <Box sx={{ minWidth: 0, display: 'flex', alignItems: 'baseline', gap: 0.75 }}>
          <Typography
            variant="body2"
            noWrap
            sx={{ minWidth: 0, fontWeight: selected ? 600 : 400 }}
            title={item.name}
          >
            {item.name}
          </Typography>
          {tag && (
            <Typography
              variant="caption"
              sx={{ color: 'text.disabled', flexShrink: 0, fontSize: 10 }}
            >
              · {tag}
            </Typography>
          )}
        </Box>
      </ListItemButton>
    </ListItem>
  )
}

import { Drawer, Descriptions, Spin } from 'antd'
import type { DescriptionsProps } from 'antd'

interface DetailDrawerProps {
  title: string
  open: boolean
  onClose: () => void
  items: DescriptionsProps['items']
  loading?: boolean
  width?: number
}

export default function DetailDrawer({
  title,
  open,
  onClose,
  items,
  loading = false,
  width = 600,
}: DetailDrawerProps) {
  return (
    <Drawer
      title={title}
      open={open}
      onClose={onClose}
      width={width}
      destroyOnClose
    >
      <Spin spinning={loading}>
        <Descriptions column={2} bordered size="small" items={items} />
      </Spin>
    </Drawer>
  )
}

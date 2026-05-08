import { Table, Card, Space, type TableProps, type TablePaginationConfig } from 'antd'

interface ProTableProps<T> {
  columns: TableProps<T>['columns']
  dataSource: T[]
  loading?: boolean
  total?: number
  page?: number
  pageSize?: number
  onPageChange?: (page: number, pageSize: number) => void
  toolbar?: React.ReactNode
  rowKey?: string
  scroll?: TableProps<T>['scroll']
  bordered?: boolean
}

export default function ProTable<T extends object>({
  columns,
  dataSource,
  loading = false,
  total = 0,
  page = 1,
  pageSize = 10,
  onPageChange,
  toolbar,
  rowKey = 'id',
  scroll = { x: 'max-content' },
  bordered = true,
}: ProTableProps<T>) {
  const handleTableChange = (pagination: TablePaginationConfig) => {
    onPageChange?.(pagination.current || 1, pagination.pageSize || 10)
  }

  return (
    <Card bordered={false}>
      {toolbar && (
        <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'flex-end' }}>
          <Space>{toolbar}</Space>
        </div>
      )}
      <Table<T>
        rowKey={rowKey}
        columns={columns}
        dataSource={dataSource}
        loading={loading}
        scroll={scroll}
        bordered={bordered}
        size="middle"
        pagination={{
          current: page,
          pageSize,
          total,
          showSizeChanger: true,
          showQuickJumper: true,
          pageSizeOptions: ['10', '20', '50', '100'],
          showTotal: (t) => `共 ${t} 条`,
        }}
        onChange={handleTableChange}
      />
    </Card>
  )
}

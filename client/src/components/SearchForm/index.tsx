import { Button, Form, Input, Select, DatePicker, Row, Col, Space } from 'antd'
import { SearchOutlined, ReloadOutlined } from '@ant-design/icons'

const { RangePicker } = DatePicker

export interface SearchField {
  name: string
  label: string
  type?: 'input' | 'select' | 'dateRange' | 'number'
  placeholder?: string
  options?: { label: string; value: string | number }[]
  span?: number
}

interface SearchFormProps {
  fields: SearchField[]
  onSearch: (values: Record<string, unknown>) => void
  onReset?: () => void
  loading?: boolean
}

export default function SearchForm({ fields, onSearch, onReset, loading }: SearchFormProps) {
  const [form] = Form.useForm()

  const handleReset = () => {
    form.resetFields()
    onReset?.()
  }

  const renderField = (field: SearchField) => {
    switch (field.type) {
      case 'select':
        return (
          <Select allowClear placeholder={field.placeholder || `请选择${field.label}`}>
            {field.options?.map((opt) => (
              <Select.Option key={opt.value} value={opt.value}>
                {opt.label}
              </Select.Option>
            ))}
          </Select>
        )
      case 'dateRange':
        return <RangePicker style={{ width: '100%' }} placeholder={['开始日期', '结束日期']} />
      case 'number':
        return <Input type="number" placeholder={field.placeholder || `请输入${field.label}`} />
      default:
        return <Input allowClear placeholder={field.placeholder || `请输入${field.label}`} />
    }
  }

  return (
    <Form form={form} layout="inline" onFinish={onSearch} style={{ marginBottom: 16 }}>
      <Row gutter={[16, 12]} style={{ width: '100%' }}>
        {fields.map((field) => (
          <Col key={field.name} span={field.span || 6}>
            <Form.Item name={field.name} label={field.label} style={{ width: '100%' }}>
              {renderField(field)}
            </Form.Item>
          </Col>
        ))}
        <Col>
          <Space>
            <Button type="primary" htmlType="submit" icon={<SearchOutlined />} loading={loading}>
              查询
            </Button>
            <Button onClick={handleReset} icon={<ReloadOutlined />}>
              重置
            </Button>
          </Space>
        </Col>
      </Row>
    </Form>
  )
}

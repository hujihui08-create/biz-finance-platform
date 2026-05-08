import { Card, Statistic, Row, Col, Typography } from 'antd'
import {
  ArrowUpOutlined,
  ArrowDownOutlined,
  DollarOutlined,
  UserOutlined,
  ShoppingCartOutlined,
  BankOutlined,
} from '@ant-design/icons'
import { useAuthStore } from '@/stores/authStore'

const { Title, Paragraph } = Typography

export default function Dashboard() {
  const user = useAuthStore((s) => s.user)

  return (
    <div>
      <div style={{ marginBottom: 32 }}>
        <Title level={4} style={{ margin: 0 }}>
          欢迎回来，{user?.nickname || user?.username || '用户'}
        </Title>
        <Paragraph type="secondary" style={{ margin: '4px 0 0' }}>
          今天是 {new Date().toLocaleDateString('zh-CN', { year: 'numeric', month: 'long', day: 'numeric', weekday: 'long' })}
        </Paragraph>
      </div>

      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} lg={6}>
          <Card hoverable>
            <Statistic
              title="总收入"
              value={112893.45}
              precision={2}
              valueStyle={{ color: '#059669' }}
              prefix={<ArrowUpOutlined />}
              suffix="元"
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card hoverable>
            <Statistic
              title="总支出"
              value={45231.28}
              precision={2}
              valueStyle={{ color: '#DC2626' }}
              prefix={<ArrowDownOutlined />}
              suffix="元"
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card hoverable>
            <Statistic title="用户数量" value={1128} prefix={<UserOutlined />} />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card hoverable>
            <Statistic title="订单数量" value={856} prefix={<ShoppingCartOutlined />} />
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]} style={{ marginTop: 24 }}>
        <Col xs={24} lg={12}>
          <Card title="快捷操作" size="small">
            <Row gutter={[16, 16]}>
              <Col span={8}>
                <Card hoverable size="small">
                  <Statistic
                    title="创建订单"
                    value=""
                    prefix={<DollarOutlined style={{ fontSize: 24, color: '#2563EB' }} />}
                    valueStyle={{ display: 'none' }}
                  />
                </Card>
              </Col>
              <Col span={8}>
                <Card hoverable size="small">
                  <Statistic
                    title="客户管理"
                    value=""
                    prefix={<UserOutlined style={{ fontSize: 24, color: '#059669' }} />}
                    valueStyle={{ display: 'none' }}
                  />
                </Card>
              </Col>
              <Col span={8}>
                <Card hoverable size="small">
                  <Statistic
                    title="财务报表"
                    value=""
                    prefix={<BankOutlined style={{ fontSize: 24, color: '#0891B2' }} />}
                    valueStyle={{ display: 'none' }}
                  />
                </Card>
              </Col>
            </Row>
          </Card>
        </Col>
        <Col xs={24} lg={12}>
          <Card title="最近动态" size="small">
            <Paragraph type="secondary" style={{ textAlign: 'center', padding: '24px 0' }}>
              暂无最近动态
            </Paragraph>
          </Card>
        </Col>
      </Row>
    </div>
  )
}

export interface MenuItem {
  key: string
  label: string
  icon: string
  path: string
  children?: MenuItem[]
}

export const menuConfig: MenuItem[] = [
  {
    key: 'dashboard',
    label: '首页',
    icon: 'DashboardOutlined',
    path: '/',
  },
]

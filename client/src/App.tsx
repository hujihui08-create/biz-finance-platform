import { useEffect } from 'react'
import { BrowserRouter, useRoutes } from 'react-router-dom'
import { ConfigProvider } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import { routes } from '@/routes'
import { useAuthStore } from '@/stores/authStore'

function RouteElement() {
  const element = useRoutes(routes)
  return element
}

function App() {
  const initAuth = useAuthStore((s) => s.initAuth)

  useEffect(() => {
    initAuth()
  }, [initAuth])

  return (
    <ConfigProvider
      locale={zhCN}
      theme={{
        token: {
          colorPrimary: '#2563EB',
          borderRadius: 6,
          fontSize: 14,
          colorSuccess: '#059669',
          colorError: '#DC2626',
          colorWarning: '#D97706',
          colorInfo: '#0891B2',
          colorTextBase: '#0F172A',
          colorTextSecondary: '#334155',
          colorTextTertiary: '#64748B',
          colorBorder: '#CBD5E1',
          colorBgElevated: '#F8FAFC',
        },
        components: {
          Layout: {
            headerBg: '#fff',
            bodyBg: '#F8FAFC',
            siderBg: '#F8FAFC',
          },
          Menu: {
            itemBorderRadius: 6,
            itemMarginInline: 8,
            itemBg: 'transparent',
            itemColor: '#475569',
            itemHoverBg: '#F1F5F9',
            itemHoverColor: '#0F172A',
            itemSelectedBg: '#FFFFFF',
            itemSelectedColor: '#0F172A',
          },
          Table: {
            headerBg: '#F8FAFC',
            headerColor: '#64748B',
            rowHoverBg: '#FAFBFC',
            borderColor: '#F1F5F9',
          },
          Card: {
            paddingLG: 16,
          },
          Button: {
            primaryShadow: 'none',
          },
        },
      }}
    >
      <BrowserRouter>
        <RouteElement />
      </BrowserRouter>
    </ConfigProvider>
  )
}

export default App

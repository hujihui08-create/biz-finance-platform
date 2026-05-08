import { useAuthStore } from '../stores/authStore'

export function usePermission() {
  const user = useAuthStore((state) => state.user)

  const hasRole = (role: string): boolean => {
    return user?.roles?.includes(role) ?? false
  }

  const hasAnyRole = (roles: string[]): boolean => {
    return roles.some((role) => hasRole(role))
  }

  const hasPermission = (permission: string): boolean => {
    return user?.permissions?.includes(permission) ?? false
  }

  const hasAnyPermission = (permissions: string[]): boolean => {
    return permissions.some((perm) => hasPermission(perm))
  }

  return {
    user,
    hasRole,
    hasAnyRole,
    hasPermission,
    hasAnyPermission,
  }
}

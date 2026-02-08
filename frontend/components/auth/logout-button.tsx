'use client';

import { useAuth } from '@/lib/auth/auth-context';
import { Button } from '@/components/ui/button';
import { LogOut } from 'lucide-react';

export function LogoutButton() {
  const { logout, user } = useAuth();

  return (
    <div className="flex items-center gap-2">
      {user && <span className="text-sm text-gray-600">{user.email}</span>}
      <Button onClick={logout} variant="outline" size="sm">
        <LogOut className="h-4 w-4 mr-2" />
        Logout
      </Button>
    </div>
  );
}

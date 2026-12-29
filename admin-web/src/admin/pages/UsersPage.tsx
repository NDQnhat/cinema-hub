import { useEffect, useState } from 'react';
import { Button, ConfigProvider, Empty, message, Modal, Space, Table, Tag, Tooltip } from 'antd';
import { DeleteOutlined, StopOutlined } from '@ant-design/icons';
import { UserCheck } from 'lucide-react';
import type { User } from '../../types/models';
import { AdminApis } from '../apis';
import type { Gender } from '../../types/enum_type/Gender';

type PaymentLike = {
  status?: string;
  amount?: number;
  paymentTime?: string;
  createdAt?: string;
  created_at?: string;
};

interface UserTableData extends User {
  key: string;
  paymentInfo?: {
    totalPayments: number;
    totalAmount: number;
    lastPaymentDate?: string;
  };
}

const formatDate = (date?: string) => {
  if (!date) return '-';
  const parsed = new Date(date);
  return Number.isNaN(parsed.getTime()) ? '-' : parsed.toLocaleDateString('vi-VN');
};

const getUserName = (record: UserTableData) =>
  record.fullName || `${record.firstName || ''} ${record.lastName || ''}`.trim() || record.email;

const GENDER_LABELS: Record<Gender, string> = {
  MALE: 'Nam',
  FEMALE: 'Nu',
  OTHER: 'Khac',
};

export default function UsersPage() {
  const [users, setUsers] = useState<UserTableData[]>([]);
  const [pagination, setPagination] = useState({
    current: 1,
    pageSize: 10,
  });

  const fetchUsers = async () => {
    try {
      // Batch-fetch in 3 parallel requests instead of 1 + N + M waterfall
      const [usersData, bookingsResult, paymentsResult] = await Promise.all([
        AdminApis.user.getAll(),
        AdminApis.bookings.getAll().then((d) => ({ ok: true as const, data: d })).catch(() => ({ ok: false as const, data: [] })),
        AdminApis.payments.getAll().then((d) => ({ ok: true as const, data: d })).catch(() => ({ ok: false as const, data: [] })),
      ]);
      const bookingsData = bookingsResult.data;
      const paymentsData = paymentsResult.data;
      if (!bookingsResult.ok || !paymentsResult.ok) {
        message.warning('Một phần dữ liệu đơn vé/thanh toán không tải được; thống kê chi tiêu có thể chưa đầy đủ.');
      }

      const bookingUserById = new Map<string, string>();
      for (const booking of bookingsData || []) {
        if (booking?.id != null && booking?.userId != null) {
          bookingUserById.set(String(booking.id), String(booking.userId));
        }
      }

      const paymentSummaryByUser = new Map<string, { totalPayments: number; totalAmount: number; lastPaymentDate?: string }>();
      for (const payment of (paymentsData || []) as (PaymentLike & { bookingId?: string | number; user?: { id?: string | number } })[]) {
        if (payment.status !== 'SUCCESS') continue;
        const userId =
          (payment.bookingId != null ? bookingUserById.get(String(payment.bookingId)) : undefined) ||
          (payment.user?.id ? String(payment.user.id) : undefined);
        if (!userId) continue;

        const current = paymentSummaryByUser.get(userId) || { totalPayments: 0, totalAmount: 0 };
        current.totalPayments += 1;
        current.totalAmount += Number(payment.amount || 0);

        const paymentDate = payment.paymentTime || payment.createdAt || payment.created_at;
        if (paymentDate && (!current.lastPaymentDate || new Date(paymentDate) > new Date(current.lastPaymentDate))) {
          current.lastPaymentDate = paymentDate;
        }
        paymentSummaryByUser.set(userId, current);
      }

      const formattedUsers = (usersData || []).map((user: User) => ({
        ...user,
        key: user.id,
        paymentInfo: paymentSummaryByUser.get(String(user.id)) || { totalPayments: 0, totalAmount: 0 },
      }));

      setUsers(formattedUsers);
    } catch {
      message.error('Không thể tải danh sách người dùng');
    }
  };

  useEffect(() => {
    const timeoutId = window.setTimeout(() => {
      void fetchUsers();
    }, 0);

    return () => window.clearTimeout(timeoutId);
  }, []);

  const handleBanUser = (record: UserTableData) => {
    Modal.confirm({
      title: 'Khóa người dùng',
      content: `Bạn có chắc chắn muốn khóa ${getUserName(record)}?`,
      okText: 'Khóa',
      okType: 'danger',
      cancelText: 'Hủy',
      onOk: async () => {
        try {
          const updated = await AdminApis.user.banUser(record.id);
          setUsers((prev) => prev.map((user) => user.id === record.id ? { ...user, ...updated, key: user.key } : user));
          message.success('Đã khóa người dùng');
          fetchUsers();
        } catch {
          message.error('Không thể khóa người dùng');
        }
      },
    });
  };

  const handleUnbanUser = (record: UserTableData) => {
    Modal.confirm({
      title: 'Mở khóa người dùng',
      content: `Bạn có chắc chắn muốn mở khóa ${getUserName(record)}?`,
      okText: 'Mở khóa',
      cancelText: 'Hủy',
      onOk: async () => {
        try {
          const updated = await AdminApis.user.unbanUser(record.id);
          setUsers((prev) => prev.map((user) => user.id === record.id ? { ...user, ...updated, key: user.key } : user));
          message.success('Đã mở khóa người dùng');
          fetchUsers();
        } catch {
          message.error('Không thể mở khóa người dùng');
        }
      },
    });
  };

  const handleDeleteUser = (record: UserTableData) => {
    Modal.confirm({
      title: 'Xóa người dùng',
      content: `Bạn có chắc chắn muốn xóa ${getUserName(record)}? Hành động này không thể hoàn tác.`,
      okText: 'Xóa',
      okType: 'danger',
      cancelText: 'Hủy',
      onOk: async () => {
        try {
          await AdminApis.user.deleteUser(record.id);
          message.success('Đã xóa người dùng');
          fetchUsers();
        } catch {
          message.error('Không thể xóa người dùng');
        }
      },
    });
  };

  const columns = [
    {
      title: 'Người dùng',
      key: 'name',
      width: 240,
      render: (_: string, record: UserTableData) => (
        <div>
          <div className="text-white font-semibold">{getUserName(record)}</div>
          <div className="text-gray-500 text-xs">ID: {record.id}</div>
        </div>
      ),
    },
    {
      title: 'Email',
      dataIndex: 'email',
      key: 'email',
      width: 220,
      render: (email: string) => <span className="text-gray-300">{email}</span>,
    },
    {
      title: 'Số điện thoại',
      dataIndex: 'phone',
      key: 'phone',
      width: 140,
      render: (text: string) => <span className="text-gray-300">{text || '-'}</span>,
    },
    {
      title: 'Vai trò',
      dataIndex: 'role',
      key: 'role',
      width: 100,
      render: (role: string) => <Tag color={role === 'ADMIN' ? 'red' : role === 'STAFF' ? 'gold' : 'blue'}>{role}</Tag>,
    },
    {
      title: 'Giới tính',
      dataIndex: 'gender',
      key: 'gender',
      width: 110,
      render: (gender?: Gender) => (
        <span className="text-gray-300">{gender ? GENDER_LABELS[gender] || gender : '-'}</span>
      ),
    },
    {
      title: 'Trạng thái',
      key: 'status',
      width: 130,
      render: (_: string, record: UserTableData) => {
        if (record.isBanned || !record.isActive) return <Tag color="red">Banned</Tag>;
        if (!record.isActive) return <Tag color="orange">Inactive</Tag>;
        return <Tag color="green">Active</Tag>;
      },
    },
    {
      title: 'Ngày tham gia',
      dataIndex: 'createdAt',
      key: 'createdAt',
      width: 150,
      render: (date: string) => <span className="text-gray-300">{formatDate(date)}</span>,
    },
    {
      title: 'Thanh toán',
      key: 'paymentInfo',
      width: 200,
      render: (_: string, record: UserTableData) => {
        const paymentInfo = record.paymentInfo;
        if (!paymentInfo || paymentInfo.totalPayments === 0) {
          return <span className="text-gray-400">Chưa thanh toán</span>;
        }
        return (
          <div className="text-sm">
            <div className="text-white">{paymentInfo.totalPayments} lần</div>
            <div className="text-gray-400">{paymentInfo.totalAmount.toLocaleString('vi-VN')}đ</div>
            {paymentInfo.lastPaymentDate && (
              <div className="text-xs text-gray-500">{formatDate(paymentInfo.lastPaymentDate)}</div>
            )}
          </div>
        );
      },
    },
    {
      title: 'Thao tác',
      key: 'action',
      width: 220,
      render: (_: string, record: UserTableData) => {
        if (record.role === 'ADMIN') {
          return <span className="text-gray-500">Không thao tác</span>;
        }

        return (
          <Space>
            {record.isBanned || !record.isActive ? (
              <Tooltip title="Mở khóa người dùng">
                <Button type="primary" size="small" icon={<UserCheck size={16} />} onClick={() => handleUnbanUser(record)}>
                  Unban
                </Button>
              </Tooltip>
            ) : (
              <Tooltip title="Khóa người dùng">
                <Button type="primary" danger size="small" icon={<StopOutlined />} onClick={() => handleBanUser(record)}>
                  Ban
                </Button>
              </Tooltip>
            )}
            <Tooltip title="Xóa người dùng">
              <Button danger size="small" icon={<DeleteOutlined />} onClick={() => handleDeleteUser(record)}>
                Xóa
              </Button>
            </Tooltip>
          </Space>
        );
      },
    },
  ];

  return (
    <div className="space-y-6">
      <div className="bg-dark-300 border border-dark-100 rounded-lg p-6">
        <div className="flex items-center justify-between">
          <div>
            <h2 className="text-2xl font-bold text-white">Quản lý người dùng</h2>
            <p className="text-gray-400 text-sm mt-1">Theo dõi tài khoản, trạng thái hoạt động và lịch sử thanh toán.</p>
          </div>
          <div className="text-right">
            <div className="text-3xl font-bold text-white">{users.length}</div>
            <div className="text-gray-400 text-sm">người dùng</div>
          </div>
        </div>
      </div>

      <ConfigProvider
        theme={{
          components: {
            Table: {
              colorBgContainer: 'transparent',
              headerBg: '#1a1d23',
              headerColor: '#9ca3af',
              rowHoverBg: '#1a1d23',
              borderColor: '#2a2f3a',
            },
          },
          token: {
            colorText: '#ffffff',
            colorTextSecondary: '#9ca3af',
          },
        }}
      >
        <Table
          className="dark-table bg-dark-300 border border-dark-100 rounded-lg overflow-hidden"
          columns={columns}
          dataSource={users}
          pagination={{
            ...pagination,
            total: users.length,
            onChange: (page, pageSize) => {
              setPagination({ current: page, pageSize });
            },
          }}
          locale={{ emptyText: <Empty /> }}
          scroll={{ x: 1350 }}
          style={{ backgroundColor: 'transparent' }}
        />
      </ConfigProvider>
    </div>
  );
}

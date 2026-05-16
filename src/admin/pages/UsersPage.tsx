import { useEffect, useState } from 'react'
import { Table, Button, Space, Modal, message, Tag, Tooltip, Empty, ConfigProvider } from 'antd'
import { DeleteOutlined, StopOutlined, } from '@ant-design/icons'
import type { User } from '../../types/models'
import { AdminApis } from '../apis'
import { UserCheck, } from 'lucide-react'

interface UserTableData extends User {
    key: string;
    paymentInfo?: {
        totalPayments: number;
        totalAmount: number;
        lastPaymentDate?: string;
    };
}

export default function UsersPage() {
    const [users, setUsers] = useState<UserTableData[]>([])
    const [pagination, setPagination] = useState({
        current: 1,
        pageSize: 10,
    })

    // Fetch users
    const fetchUsers = async () => {
        try {
            const data = await AdminApis.user.getAll();
            
            // Fetch payment info for each user
            const formattedUsers = await Promise.all(
                data.map(async (user: User) => {
                    try {
                        // Get all bookings for this user
                        const bookings = await AdminApis.bookings.getByUserId(user.id);
                        
                        // Get all payments for this user's bookings
                        let totalPayments = 0;
                        let totalAmount = 0;
                        let lastPaymentDate: string | undefined;
                        
                        for (const booking of bookings || []) {
                            try {
                                const payments = await AdminApis.payments.getByBookingId(booking.id);
                                const completedPayments = (payments || []).filter((p: any) => p.status === 'COMPLETED');
                                
                                totalPayments += completedPayments.length;
                                totalAmount += completedPayments.reduce((sum: number, p: any) => sum + (p.amount || 0), 0);
                                
                                // Get latest payment date
                                completedPayments.forEach((p: any) => {
                                    if (p.paymentTime && (!lastPaymentDate || new Date(p.paymentTime) > new Date(lastPaymentDate))) {
                                        lastPaymentDate = p.paymentTime;
                                    }
                                });
                            } catch (err) {
                                console.warn(`Could not fetch payments for booking ${booking.id}`);
                            }
                        }
                        
                        return {
                            ...user,
                            key: user.id,
                            paymentInfo: {
                                totalPayments,
                                totalAmount,
                                lastPaymentDate,
                            },
                        };
                    } catch (err) {
                        console.warn(`Could not fetch payment info for user ${user.id}`);
                        return {
                            ...user,
                            key: user.id,
                            paymentInfo: {
                                totalPayments: 0,
                                totalAmount: 0,
                            },
                        };
                    }
                })
            );
            
            setUsers(formattedUsers);
        } catch (error) {
            message.error('Failed to fetch users');
        }
    }

    useEffect(() => {
        fetchUsers();
    }, []);

    // Handle ban user
    const handleBanUser = (record: UserTableData) => {
        Modal.confirm({
            title: 'Ban User',
            content: `Are you sure you want to ban ${record.firstName} ${record.lastName}?`,
            okText: 'Ban',
            okType: 'danger',
            cancelText: 'Cancel',
            onOk: async () => {
                try {
                    await AdminApis.user.banUser(record.id);
                    message.success('User banned successfully');
                    fetchUsers();
                } catch (error) {
                    message.error('Failed to ban user');
                }
            },
        })
    }

    // Handle unban user
    const handleUnbanUser = (record: UserTableData) => {
        Modal.confirm({
            title: 'Unban User',
            content: `Are you sure you want to unban ${record.firstName} ${record.lastName}?`,
            okText: 'Unban',
            okType: 'primary',
            cancelText: 'Cancel',
            onOk: async () => {
                try {
                    await AdminApis.user.unbanUser(record.id)
                    message.success('User unbanned successfully');
                    fetchUsers();
                } catch (error) {
                    message.error('Failed to unban user');
                }
            },
        })
    }

    // Handle delete user
    const handleDeleteUser = (record: UserTableData) => {
        Modal.confirm({
            title: 'Delete User',
            content: `Are you sure you want to delete ${record.firstName} ${record.lastName}? This action cannot be undone.`,
            okText: 'Delete',
            okType: 'danger',
            cancelText: 'Cancel',
            onOk: async () => {
                try {
                    await AdminApis.user.deleteUser(record.id);
                    message.success('User deleted successfully');
                    fetchUsers();
                } catch (error) {
                    message.error('Failed to delete user');
                }
            },
        })
    }

    const columns = [
        {
            title: 'Full Name',
            dataIndex: 'firstName',
            key: 'name',
            render: (_: string, record: UserTableData) => `${record.firstName} ${record.lastName}`,
            width: 150,
        },
        {
            title: 'Email',
            dataIndex: 'email',
            key: 'email',
            width: 200,
        },
        {
            title: 'Phone',
            dataIndex: 'phone',
            key: 'phone',
            width: 120,
            render: (text: string) => text || '-',
        },
        {
            title: 'Role',
            dataIndex: 'role',
            key: 'role',
            width: 100,
            render: (role: string) => (
                <Tag color={role === 'ADMIN' ? 'red' : 'blue'}>
                    {role}
                </Tag>
            ),
        },
        {
            title: 'Status',
            dataIndex: 'isActive',
            key: 'isActive',
            width: 100,
            render: (isActive: boolean) => (
                <Tag color={isActive ? 'green' : 'red'}>
                    {isActive ? 'Active' : 'Banned'}
                </Tag>
            ),
        },
        {
            title: 'Joined Date',
            dataIndex: 'createdAt',
            key: 'createdAt',
            width: 150,
            render: (date: string) => new Date(date).toLocaleDateString('vi-VN'),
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
                        <div className="text-white">
                            {paymentInfo.totalPayments} lần
                        </div>
                        <div className="text-gray-400">
                            {paymentInfo.totalAmount.toLocaleString('vi-VN')}đ
                        </div>
                        {paymentInfo.lastPaymentDate && (
                            <div className="text-xs text-gray-500">
                                {new Date(paymentInfo.lastPaymentDate).toLocaleDateString('vi-VN')}
                            </div>
                        )}
                    </div>
                );
            },
        },
        {
            title: 'Action',
            key: 'action',
            width: 200,
            render: (_: string, record: UserTableData) => {
                if (record.role == "ADMIN") {
                    return <span>No Action</span>; // Không hiển thị gì nếu không phải ADMIN
                }

                return (
                    <Space>
                        {record.isActive ? (
                            <Tooltip title="Ban this user?">
                                <Button
                                    type="primary"
                                    danger
                                    size="small"
                                    icon={<StopOutlined />}
                                    onClick={() => handleBanUser(record)}
                                >
                                    Ban
                                </Button>
                            </Tooltip>
                        ) : (
                            <Tooltip title="Unban this user?">
                                <Button
                                    type="primary"
                                    size="small"
                                    icon={<UserCheck size={16} />}
                                    onClick={() => handleUnbanUser(record)}
                                >
                                    Unban
                                </Button>
                            </Tooltip>
                        )}
                        <Tooltip title="Delete this user?">
                            <Button
                                danger
                                size="small"
                                icon={<DeleteOutlined />}
                                onClick={() => handleDeleteUser(record)}
                            >
                                Delete
                            </Button>
                        </Tooltip>
                    </Space>
                );
            }
        },
    ];

    return (
        <div>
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
                    className='dark-table'
                    columns={columns}
                    dataSource={users}
                    pagination={{
                        ...pagination,
                        total: users.length,
                        onChange: (page, pageSize) => {
                            setPagination({
                                current: page,
                                pageSize,
                            })
                        },
                    }}
                    locale={{
                        emptyText: <Empty />
                    }}
                    scroll={{ x: 1200 }}
                    style={{
                        backgroundColor: 'transparent',
                    }}
                />
            </ConfigProvider>
        </div>
    )
}

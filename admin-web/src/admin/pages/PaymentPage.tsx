import { CreditCard, DollarSign, RotateCcw } from "lucide-react";
import React, { useEffect, useState } from "react";
import { Button, Modal, message } from "antd";
import { StatCard } from "../../components/StatCard";
import { AdminApis } from "../apis";
import { getErrorMessage } from "../apis/cores/types";

type PaymentStatus = "SUCCESS" | "PENDING" | "FAILED" | "REFUNDED";

interface Payment {
  id: string;
  bookingId: string;
  amount: number;
  paymentMethod: string;
  status: PaymentStatus;
  transactionId: string;
  paymentTime?: string | null;
  user?: {
    id: string;
    firstName: string;
    lastName: string;
    email: string;
  };
}

const formatVnd = (value: number) => value.toLocaleString("vi-VN") + " ₫";

const formatDateTime = (iso: string | null | undefined) => {
  if (!iso) return "Chưa thanh toán";
  try {
    const date = new Date(iso);
    if (isNaN(date.getTime())) return "Invalid date";
    return date.toLocaleString("vi-VN");
  } catch {
    return "Invalid date";
  }
};

const statusBadge = (status: PaymentStatus) => {
  switch (status) {
    case "SUCCESS":
      return (
        <span className="inline-flex items-center px-2.5 py-0.5 rounded text-xs font-medium bg-[#e50914] text-white border border-[#e50920]">
          SUCCESS
        </span>
      );
    case "PENDING":
      return (
        <span className="inline-flex items-center px-2.5 py-0.5 rounded text-xs font-medium bg-yellow-900/20 text-yellow-500 border border-yellow-900/30">
          PENDING
        </span>
      );
    case "REFUNDED":
      return (
        <span className="inline-flex items-center px-2.5 py-0.5 rounded text-xs font-medium bg-gray-800 text-gray-300 border border-gray-700">
          REFUNDED
        </span>
      );
    case "FAILED":
      return (
        <span className="inline-flex items-center px-2.5 py-0.5 rounded text-xs font-medium bg-red-900/20 text-red-400 border border-red-900/30">
          FAILED
        </span>
      );
  }
};

const PaymentPage: React.FC = () => {
  const [payments, setPayments] = useState<Payment[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [searchText, setSearchText] = useState("");
  const [statusFilter, setStatusFilter] = useState<PaymentStatus | "ALL">("ALL");
  const [methodFilter, setMethodFilter] = useState("ALL");

  const [refundTarget, setRefundTarget] = useState<Payment | null>(null);
  const [refundReason, setRefundReason] = useState("");
  const [refunding, setRefunding] = useState(false);

  const fetchPayments = async () => {
    try {
      setLoading(true);
      const data = await AdminApis.payments.getAll();
      setPayments((data || []) as unknown as Payment[]);
      setError(null);
    } catch {
      setError("Không thể tải dữ liệu thanh toán");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void fetchPayments();
    }, 0);
    return () => window.clearTimeout(timer);
  }, []);

  const handleDirectRefund = async () => {
    if (!refundTarget) return;
    setRefunding(true);
    try {
      await AdminApis.payments.refund(refundTarget.id, refundReason);
      message.success("Đã hoàn tiền giao dịch thành công");
      setRefundTarget(null);
      setRefundReason("");
      await fetchPayments();
    } catch (err: unknown) {
      message.error(getErrorMessage(err, "Hoàn tiền thất bại"));
    } finally {
      setRefunding(false);
    }
  };

  const filteredPayments = payments.filter((p) => {
    const matchSearch =
      p.transactionId.toLowerCase().includes(searchText.toLowerCase()) ||
      p.bookingId.toLowerCase().includes(searchText.toLowerCase());
    const matchStatus = statusFilter === "ALL" || p.status === statusFilter;
    const matchMethod =
      methodFilter === "ALL" ||
      (p.paymentMethod || "").toUpperCase() === methodFilter.toUpperCase();
    return matchSearch && matchStatus && matchMethod;
  });

  const totalTransactions = payments.length;
  const totalRevenue = payments
    .filter((p) => p.status === "SUCCESS")
    .reduce((sum, p) => sum + p.amount, 0);
  const completedTransactions = payments.filter((p) => p.status === "SUCCESS").length;

  return (
    <main className="max-w-[1440px] mx-auto px-6 py-8 flex flex-col gap-6">
      <header className="border-b border-border-dark pb-6">
        <div className="flex items-center gap-3">
          <CreditCard size={30} color="red" />
          <h2 className="text-2xl font-bold text-white">Quản lý thanh toán</h2>
        </div>
        <p className="text-text-muted text-sm pl-[44px] mt-1">
          Theo dõi, đối soát và thực hiện hoàn tiền (chỉ Quản trị viên).
        </p>
      </header>

      <section className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <StatCard
          title="Tổng giao dịch"
          value={totalTransactions.toLocaleString("vi-VN")}
          icon="TGD"
          valueColor="text-[#e50914]"
        />
        <StatCard
          title="Tổng doanh thu"
          value={formatVnd(totalRevenue)}
          icon={<DollarSign color="green" />}
          valueColor="text-gray-100"
        />
        <StatCard
          title="Giao dịch thành công"
          value={completedTransactions.toLocaleString("vi-VN")}
          icon="GDTC"
          valueColor="text-gray-100"
        />
      </section>

      <section className="bg-card-dark p-4 rounded border border-border-dark flex flex-col md:flex-row gap-4">
        <input
          type="text"
          placeholder="Tìm kiếm mã giao dịch, mã đặt vé..."
          value={searchText}
          onChange={(e) => setSearchText(e.target.value)}
          className="w-full md:w-80 px-4 py-2 rounded bg-[#0f1115] border border-[#2a2f3a] text-white placeholder-slate-400 focus:outline-none focus:border-[#e50914]"
        />

        <select
          value={statusFilter}
          onChange={(e) => setStatusFilter(e.target.value as PaymentStatus | "ALL")}
          className="px-3 py-2 text-sm border border-[#2a2f3a] rounded bg-[#0f1115] text-white focus:border-[#e50914]"
        >
          <option value="ALL">Tất cả trạng thái</option>
          <option value="PENDING">Đang chờ</option>
          <option value="SUCCESS">Thành công</option>
          <option value="FAILED">Thất bại</option>
          <option value="REFUNDED">Hoàn tiền</option>
        </select>

        <select
          value={methodFilter}
          onChange={(e) => setMethodFilter(e.target.value)}
          className="px-3 py-2 text-sm border border-[#2a2f3a] rounded bg-[#0f1115] text-white focus:border-[#e50914]"
        >
          <option value="ALL">Tất cả phương thức</option>
          <option value="VNPAY">VNPAY</option>
          <option value="MOMO">MoMo</option>
          <option value="SEPAY">SePay</option>
          <option value="CASH">Tiền mặt</option>
          <option value="ZALOPAY">ZaloPay</option>
          <option value="STRIPE">Stripe</option>
        </select>
      </section>

      <section className="bg-card-dark border border-border-dark rounded overflow-x-auto">
        {loading ? (
          <div className="p-8 text-center text-gray-400">Đang tải dữ liệu...</div>
        ) : error ? (
          <div className="p-8 text-center text-red-400">{error}</div>
        ) : (
          <table className="w-full border-collapse">
            <thead className="bg-ncc-darker text-xs uppercase tracking-wider text-gray-400">
              <tr>
                <th className="px-6 py-4 text-left text-xs font-bold text-text-muted uppercase">
                  Mã giao dịch
                </th>
                <th className="px-6 py-4 text-left text-xs font-bold text-text-muted uppercase">
                  Mã đặt vé
                </th>
                <th className="px-6 py-4 text-left text-xs font-bold text-text-muted uppercase">
                  Người thanh toán
                </th>
                <th className="px-6 py-4 text-left text-xs font-bold text-text-muted uppercase">
                  Phương thức
                </th>
                <th className="px-6 py-4 text-right text-xs font-bold text-text-muted uppercase">
                  Số tiền
                </th>
                <th className="px-6 py-4 text-center text-xs font-bold text-text-muted uppercase">
                  Trạng thái
                </th>
                <th className="px-6 py-4 text-left text-xs font-bold text-text-muted uppercase">
                  Thời điểm
                </th>
                <th className="px-6 py-4 text-right text-xs font-bold text-text-muted uppercase">
                  Thao tác
                </th>
              </tr>
            </thead>

            <tbody className="divide-y divide-border-dark text-sm">
              {filteredPayments.length > 0 ? (
                filteredPayments.map((p) => (
                  <tr key={p.id} className="hover:bg-white/5">
                    <td className="px-6 py-4 font-mono text-white">
                      {p.transactionId || "N/A"}
                    </td>
                    <td className="px-6 py-4 text-slate-400 font-mono">{p.bookingId}</td>
                    <td className="px-6 py-4 text-white">
                      {p.user
                        ? `${p.user.firstName || ""} ${p.user.lastName || ""}`.trim() ||
                          p.user.email ||
                          "N/A"
                        : "N/A"}
                    </td>
                    <td className="px-6 py-4 text-white">{p.paymentMethod}</td>
                    <td className="px-6 py-4 text-right font-mono text-white">
                      {formatVnd(p.amount)}
                    </td>
                    <td className="px-6 py-4 text-center">{statusBadge(p.status)}</td>
                    <td className="px-6 py-4 text-gray-400 font-mono text-sm">
                      {formatDateTime(p.paymentTime)}
                    </td>
                    <td className="px-6 py-4 text-right">
                      {p.status === "SUCCESS" && (
                        <Button
                          size="small"
                          danger
                          icon={<RotateCcw size={13} />}
                          onClick={() => {
                            setRefundReason("Hoàn tiền trực tiếp bởi Quản trị viên");
                            setRefundTarget(p);
                          }}
                        >
                          Hoàn tiền
                        </Button>
                      )}
                    </td>
                  </tr>
                ))
              ) : (
                <tr>
                  <td colSpan={8} className="px-6 py-8 text-center text-gray-400">
                    Không có dữ liệu
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        )}
      </section>

      <Modal
        open={Boolean(refundTarget)}
        onCancel={() => !refunding && setRefundTarget(null)}
        footer={null}
        title={refundTarget ? `Hoàn tiền giao dịch ${refundTarget.transactionId}` : "Hoàn tiền"}
        destroyOnClose
      >
        {refundTarget && (
          <div className="space-y-4 mt-3">
            <p className="text-sm text-gray-300">
              Số tiền hoàn:{" "}
              <span className="font-bold text-white">{formatVnd(refundTarget.amount)}</span>
            </p>
            <textarea
              rows={3}
              value={refundReason}
              onChange={(e) => setRefundReason(e.target.value)}
              placeholder="Nhập lý do hoàn tiền..."
              className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white"
            />
            <div className="flex justify-end gap-2">
              <Button onClick={() => setRefundTarget(null)} disabled={refunding}>
                Hủy
              </Button>
              <Button type="primary" danger loading={refunding} onClick={handleDirectRefund}>
                Xác nhận hoàn tiền
              </Button>
            </div>
          </div>
        )}
      </Modal>
    </main>
  );
};

export default PaymentPage;

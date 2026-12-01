"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { Package, Receipt } from "lucide-react";
import { api, ApiError } from "@/lib/api";
import { useAuth } from "@/context/AuthContext";
import type { Order } from "@/types/api";
import { formatDate, formatPrice } from "@/lib/format";

export default function OrdersPage() {
  const { user, loading: authLoading } = useAuth();
  const router = useRouter();

  const [tab, setTab] = useState<"purchases" | "sales">("purchases");
  const [purchases, setPurchases] = useState<Order[]>([]);
  const [sales, setSales] = useState<Order[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!authLoading && !user) {
      router.replace("/login");
      return;
    }
    if (!user) return;

    Promise.all([api.orders.listPurchases(), api.orders.listSales()])
      .then(([pRes, sRes]) => {
        setPurchases(pRes.data || []);
        setSales(sRes.data || []);
      })
      .catch((err) =>
        setError(
          err instanceof ApiError ? err.message : "Failed to load orders."
        )
      )
      .finally(() => setLoading(false));
  }, [authLoading, user, router]);

  if (authLoading || loading) {
    return (
      <div className="mx-auto max-w-5xl px-4 py-10 text-sm text-slate-500">
        Loading orders...
      </div>
    );
  }

  const activeList = tab === "purchases" ? purchases : sales;

  return (
    <div className="mx-auto max-w-5xl px-4 py-10 sm:px-6 lg:px-8">
      <div className="mb-6 flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div className="flex items-center gap-2">
          <Package className="h-6 w-6 text-indigo-600" />
          <h1 className="text-2xl font-bold text-slate-900">Orders</h1>
        </div>

        <div className="inline-flex rounded-lg border border-slate-200 bg-white p-1">
          <button
            type="button"
            onClick={() => setTab("purchases")}
            className={`rounded-md px-4 py-1.5 text-sm font-medium transition ${
              tab === "purchases"
                ? "bg-indigo-600 text-white"
                : "text-slate-600 hover:text-slate-900"
            }`}
          >
            My Purchases ({purchases.length})
          </button>
          <button
            type="button"
            onClick={() => setTab("sales")}
            className={`rounded-md px-4 py-1.5 text-sm font-medium transition ${
              tab === "sales"
                ? "bg-indigo-600 text-white"
                : "text-slate-600 hover:text-slate-900"
            }`}
          >
            My Sales ({sales.length})
          </button>
        </div>
      </div>

      <p className="mb-6 text-xs text-slate-500">
        Note: All orders represent simulated purchases — no real payment
        processing occurs.
      </p>

      {error && (
        <div
          role="alert"
          className="rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700"
        >
          {error}
        </div>
      )}

      {!error && activeList.length === 0 && (
        <div className="rounded-xl border border-dashed border-slate-300 bg-white p-12 text-center">
          <Receipt className="mx-auto h-10 w-10 text-slate-300" />
          <h2 className="mt-3 text-base font-semibold text-slate-900">
            {tab === "purchases" ? "No purchases yet" : "No sales yet"}
          </h2>
          <p className="mt-1 text-sm text-slate-600">
            {tab === "purchases"
              ? "Items you buy will appear here."
              : "Orders from buyers who purchase your listings will appear here."}
          </p>
        </div>
      )}

      {activeList.length > 0 && (
        <div className="space-y-4">
          {activeList.map((order) => (
            <div
              key={order.id}
              className="flex flex-col justify-between gap-4 rounded-xl border border-slate-200 bg-white p-5 shadow-xs sm:flex-row sm:items-center"
            >
              <div>
                <Link
                  href={`/products/${order.product_id}`}
                  className="text-base font-semibold text-slate-900 hover:text-indigo-600"
                >
                  {order.product?.title || "Product"}
                </Link>
                <p className="mt-1 text-xs text-slate-500">
                  Order #{order.id.slice(0, 8)} • {formatDate(order.created_at)}
                  {tab === "purchases" && order.seller?.name
                    ? ` • Seller: ${order.seller.name}`
                    : ""}
                  {tab === "sales" && order.buyer?.name
                    ? ` • Buyer: ${order.buyer.name}`
                    : ""}
                </p>
              </div>

              <div className="flex items-center gap-4">
                <span className="rounded-full bg-emerald-50 px-2.5 py-0.5 text-xs font-medium text-emerald-700 ring-1 ring-emerald-200">
                  {order.status}
                </span>
                <span className="text-lg font-bold text-slate-900">
                  {formatPrice(order.amount)}
                </span>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

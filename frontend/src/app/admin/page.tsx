"use client";

import React, { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { ShieldAlert, ShieldCheck, Users, Package, CheckCircle, ShoppingBag } from "lucide-react";
import { api, ApiError } from "@/lib/api";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import type { AdminStats, Product, ProductStatus } from "@/types/api";
import { formatDate, formatPrice, statusColorClass } from "@/lib/format";

export default function AdminDashboardPage() {
  const { user, loading: authLoading } = useAuth();
  const { toast } = useToast();

  const [stats, setStats] = useState<AdminStats | null>(null);
  const [products, setProducts] = useState<Product[]>([]);
  const [statusFilter, setStatusFilter] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [updatingId, setUpdatingId] = useState<string | null>(null);

  const loadData = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [statsRes, prodRes] = await Promise.all([
        api.admin.getStats(),
        api.admin.listProducts({
          status: statusFilter || undefined,
          limit: 50,
        }),
      ]);
      setStats(statsRes.data);
      setProducts(prodRes.data || []);
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : "Failed to load admin dashboard."
      );
    } finally {
      setLoading(false);
    }
  }, [statusFilter]);

  useEffect(() => {
    if (authLoading) return;
    if (!user || user.role !== "ADMIN") {
      setLoading(false);
      return;
    }
    void loadData();
  }, [authLoading, user, loadData]);

  const handleStatusChange = async (product: Product, newStatus: ProductStatus) => {
    const confirmed = window.confirm(
      `Change status of "${product.title}" from ${product.status} to ${newStatus}?`
    );
    if (!confirmed) return;

    setUpdatingId(product.id);
    try {
      const { data } = await api.admin.updateProductStatus(product.id, newStatus);
      setProducts((prev) =>
        prev.map((p) => (p.id === data.id ? data : p))
      );
      toast(`Listing marked as ${newStatus}.`, "success");
      const statsRes = await api.admin.getStats();
      setStats(statsRes.data);
    } catch (err) {
      toast(
        err instanceof ApiError ? err.message : "Failed to update status.",
        "error"
      );
    } finally {
      setUpdatingId(null);
    }
  };

  if (authLoading) {
    return (
      <div className="mx-auto max-w-6xl px-4 py-12 text-sm text-slate-500">
        Verifying admin access...
      </div>
    );
  }

  if (!user || user.role !== "ADMIN") {
    return (
      <div className="mx-auto max-w-xl px-4 py-16 text-center">
        <div className="rounded-2xl border border-red-200 bg-red-50 p-8">
          <ShieldAlert className="mx-auto h-10 w-10 text-red-600" />
          <h1 className="mt-3 text-xl font-bold text-red-900">
            Admin Access Required
          </h1>
          <p className="mt-2 text-sm text-red-700">
            You do not have permission to view the admin dashboard.
          </p>
          <Link
            href="/"
            className="mt-5 inline-block rounded-lg bg-slate-900 px-4 py-2 text-sm font-medium text-white hover:bg-slate-800"
          >
            Return to Marketplace
          </Link>
        </div>
      </div>
    );
  }

  return (
    <div className="mx-auto max-w-7xl px-4 py-10 sm:px-6 lg:px-8">
      <div className="mb-8 flex items-center gap-2">
        <ShieldCheck className="h-7 w-7 text-indigo-600" />
        <h1 className="text-2xl font-bold text-slate-900">Admin Dashboard</h1>
      </div>

      {error && (
        <div
          role="alert"
          className="mb-6 rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700"
        >
          {error}
        </div>
      )}

      {/* Stats */}
      {stats && (
        <div className="mb-10 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-xs">
            <div className="flex items-center justify-between text-slate-500">
              <span className="text-sm font-medium">Total Users</span>
              <Users className="h-5 w-5 text-indigo-500" />
            </div>
            <p className="mt-2 text-3xl font-bold text-slate-900">
              {stats.total_users}
            </p>
          </div>
          <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-xs">
            <div className="flex items-center justify-between text-slate-500">
              <span className="text-sm font-medium">Active Listings</span>
              <ShoppingBag className="h-5 w-5 text-emerald-500" />
            </div>
            <p className="mt-2 text-3xl font-bold text-slate-900">
              {stats.total_active_products}
            </p>
          </div>
          <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-xs">
            <div className="flex items-center justify-between text-slate-500">
              <span className="text-sm font-medium">Sold Listings</span>
              <CheckCircle className="h-5 w-5 text-amber-500" />
            </div>
            <p className="mt-2 text-3xl font-bold text-slate-900">
              {stats.total_sold_products}
            </p>
          </div>
          <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-xs">
            <div className="flex items-center justify-between text-slate-500">
              <span className="text-sm font-medium">Completed Orders</span>
              <Package className="h-5 w-5 text-blue-500" />
            </div>
            <p className="mt-2 text-3xl font-bold text-slate-900">
              {stats.total_orders}
            </p>
          </div>
        </div>
      )}

      {/* Moderation Table */}
      <div className="rounded-xl border border-slate-200 bg-white shadow-xs">
        <div className="flex flex-col justify-between gap-3 border-b border-slate-200 p-5 sm:flex-row sm:items-center">
          <h2 className="text-lg font-semibold text-slate-900">
            Product Moderation
          </h2>
          <select
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value)}
            aria-label="Filter products by status"
            className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm"
          >
            <option value="">All Statuses</option>
            <option value="ACTIVE">Active</option>
            <option value="SOLD">Sold</option>
            <option value="ARCHIVED">Archived</option>
          </select>
        </div>

        {loading ? (
          <div className="p-8 text-center text-sm text-slate-500">
            Loading listings...
          </div>
        ) : products.length === 0 ? (
          <div className="p-8 text-center text-sm text-slate-500">
            No products found.
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="border-b border-slate-200 bg-slate-50 text-xs uppercase text-slate-500">
                <tr>
                  <th className="px-5 py-3">Product</th>
                  <th className="px-5 py-3">Price</th>
                  <th className="px-5 py-3">Status</th>
                  <th className="px-5 py-3">Listed</th>
                  <th className="px-5 py-3 text-right">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-200">
                {products.map((product) => (
                  <tr key={product.id} className="hover:bg-slate-50/50">
                    <td className="px-5 py-3 font-medium text-slate-900">
                      <Link
                        href={`/products/${product.id}`}
                        className="hover:text-indigo-600"
                      >
                        {product.title}
                      </Link>
                    </td>
                    <td className="px-5 py-3 text-slate-700">
                      {formatPrice(product.price)}
                    </td>
                    <td className="px-5 py-3">
                      <span
                        className={`rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ${statusColorClass(
                          product.status
                        )}`}
                      >
                        {product.status}
                      </span>
                    </td>
                    <td className="px-5 py-3 text-slate-500">
                      {formatDate(product.created_at)}
                    </td>
                    <td className="px-5 py-3 text-right">
                      {product.status === "ACTIVE" && (
                        <button
                          type="button"
                          disabled={updatingId === product.id}
                          onClick={() => handleStatusChange(product, "ARCHIVED")}
                          className="rounded-lg border border-amber-200 bg-amber-50 px-3 py-1 text-xs font-medium text-amber-800 hover:bg-amber-100 disabled:opacity-50"
                        >
                          Archive
                        </button>
                      )}
                      {product.status === "ARCHIVED" && (
                        <button
                          type="button"
                          disabled={updatingId === product.id}
                          onClick={() => handleStatusChange(product, "ACTIVE")}
                          className="rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-1 text-xs font-medium text-emerald-800 hover:bg-emerald-100 disabled:opacity-50"
                        >
                          Restore
                        </button>
                      )}
                      {product.status === "SOLD" && (
                        <span className="text-xs text-slate-400">Locked</span>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  );
}

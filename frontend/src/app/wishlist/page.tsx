"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { Heart, Trash2 } from "lucide-react";
import { api, ApiError } from "@/lib/api";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import type { WishlistItem } from "@/types/api";
import { formatPrice, statusColorClass } from "@/lib/format";

export default function WishlistPage() {
  const { user, loading: authLoading } = useAuth();
  const { toast } = useToast();
  const router = useRouter();

  const [items, setItems] = useState<WishlistItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [removingId, setRemovingId] = useState<string | null>(null);

  useEffect(() => {
    if (!authLoading && !user) {
      router.replace("/login");
      return;
    }
    if (!user) return;

    api.wishlist
      .list()
      .then((res) => setItems(res.data || []))
      .catch((err) =>
        setError(
          err instanceof ApiError ? err.message : "Failed to load wishlist."
        )
      )
      .finally(() => setLoading(false));
  }, [authLoading, user, router]);

  const handleRemove = async (productId: string) => {
    if (removingId) return;
    setRemovingId(productId);
    try {
      await api.wishlist.remove(productId);
      setItems((prev) => prev.filter((item) => item.product_id !== productId));
      toast("Removed from wishlist.", "info");
    } catch (err) {
      toast(
        err instanceof ApiError ? err.message : "Failed to remove item.",
        "error"
      );
    } finally {
      setRemovingId(null);
    }
  };

  if (authLoading || loading) {
    return (
      <div className="mx-auto max-w-5xl px-4 py-10 text-sm text-slate-500">
        Loading wishlist...
      </div>
    );
  }

  return (
    <div className="mx-auto max-w-5xl px-4 py-10 sm:px-6 lg:px-8">
      <div className="mb-8 flex items-center gap-2">
        <Heart className="h-6 w-6 text-rose-500" />
        <h1 className="text-2xl font-bold text-slate-900">My Wishlist</h1>
      </div>

      {error && (
        <div
          role="alert"
          className="rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700"
        >
          {error}
        </div>
      )}

      {!error && items.length === 0 && (
        <div className="rounded-xl border border-dashed border-slate-300 bg-white p-12 text-center">
          <Heart className="mx-auto h-10 w-10 text-slate-300" />
          <h2 className="mt-3 text-base font-semibold text-slate-900">
            Your wishlist is empty
          </h2>
          <p className="mt-1 text-sm text-slate-600">
            Save listings you like so you can find them quickly later.
          </p>
          <Link
            href="/products"
            className="mt-4 inline-block rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-700"
          >
            Browse Marketplace
          </Link>
        </div>
      )}

      {items.length > 0 && (
        <div className="space-y-4">
          {items.map((item) => {
            const product = item.product;
            return (
              <div
                key={item.id}
                className="flex flex-col justify-between gap-4 rounded-xl border border-slate-200 bg-white p-4 shadow-xs sm:flex-row sm:items-center"
              >
                <div className="flex items-center gap-4">
                  <Link
                    href={`/products/${item.product_id}`}
                    className="text-base font-semibold text-slate-900 hover:text-indigo-600"
                  >
                    {product?.title || "Product"}
                  </Link>
                  {product && (
                    <span
                      className={`rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ${statusColorClass(
                        product.status
                      )}`}
                    >
                      {product.status}
                    </span>
                  )}
                </div>

                <div className="flex items-center gap-4">
                  {product && (
                    <span className="text-base font-bold text-slate-900">
                      {formatPrice(product.price)}
                    </span>
                  )}
                  <Link
                    href={`/products/${item.product_id}`}
                    className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
                  >
                    View
                  </Link>
                  <button
                    type="button"
                    disabled={removingId === item.product_id}
                    onClick={() => handleRemove(item.product_id)}
                    aria-label="Remove from wishlist"
                    className="inline-flex items-center gap-1 rounded-lg border border-red-200 bg-red-50 px-3 py-1.5 text-xs font-medium text-red-700 hover:bg-red-100 disabled:opacity-50"
                  >
                    <Trash2 className="h-3.5 w-3.5" />
                    Remove
                  </button>
                </div>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}

"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import {
  ArrowLeft,
  Edit,
  Heart,
  ImageOff,
  ShoppingCart,
  Trash2,
  User as UserIcon,
} from "lucide-react";
import { api, ApiError } from "@/lib/api";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import type { Product } from "@/types/api";
import {
  formatCondition,
  formatDate,
  formatPrice,
  statusColorClass,
} from "@/lib/format";

export default function ProductDetailPage() {
  const params = useParams<{ id: string }>();
  const router = useRouter();
  const { user } = useAuth();
  const { toast } = useToast();

  const [product, setProduct] = useState<Product | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [imgError, setImgError] = useState(false);

  const [inWishlist, setInWishlist] = useState(false);
  const [wishlistBusy, setWishlistBusy] = useState(false);
  const [purchaseBusy, setPurchaseBusy] = useState(false);
  const [deleteBusy, setDeleteBusy] = useState(false);

  useEffect(() => {
    let active = true;
    async function load() {
      setLoading(true);
      setError(null);
      try {
        const { data } = await api.products.getById(params.id);
        if (!active) return;
        setProduct(data);

        if (user) {
          try {
            const wRes = await api.wishlist.list();
            if (active && wRes.data) {
              setInWishlist(wRes.data.some((w) => w.product_id === data.id));
            }
          } catch {
            // ignore wishlist check error
          }
        }
      } catch (err) {
        if (!active) return;
        setError(
          err instanceof ApiError ? err.message : "Product not found."
        );
      } finally {
        if (active) setLoading(false);
      }
    }
    void load();
    return () => {
      active = false;
    };
  }, [params.id, user]);

  const handleWishlistToggle = async () => {
    if (!user) {
      router.push("/login");
      return;
    }
    if (!product || wishlistBusy) return;

    setWishlistBusy(true);
    try {
      if (inWishlist) {
        await api.wishlist.remove(product.id);
        setInWishlist(false);
        toast("Removed from wishlist.", "info");
      } else {
        await api.wishlist.add(product.id);
        setInWishlist(true);
        toast("Saved to wishlist!", "success");
      }
    } catch (err) {
      toast(
        err instanceof ApiError ? err.message : "Wishlist update failed.",
        "error"
      );
    } finally {
      setWishlistBusy(false);
    }
  };

  const handlePurchase = async () => {
    if (!user) {
      router.push("/login");
      return;
    }
    if (!product || purchaseBusy) return;

    const confirmed = window.confirm(
      `Confirm simulated purchase of "${product.title}" for ${formatPrice(
        product.price
      )}? (No real payment is processed.)`
    );
    if (!confirmed) return;

    setPurchaseBusy(true);
    try {
      await api.orders.create(product.id);
      setProduct({ ...product, status: "SOLD" });
      toast("Simulated purchase completed!", "success");
      router.push("/orders");
    } catch (err) {
      toast(
        err instanceof ApiError ? err.message : "Purchase failed.",
        "error"
      );
    } finally {
      setPurchaseBusy(false);
    }
  };

  const handleDelete = async () => {
    if (!product || deleteBusy) return;
    const confirmed = window.confirm(
      `Delete "${product.title}"? This action cannot be undone.`
    );
    if (!confirmed) return;

    setDeleteBusy(true);
    try {
      await api.products.delete(product.id);
      toast("Listing deleted.", "info");
      router.push("/products");
    } catch (err) {
      toast(
        err instanceof ApiError ? err.message : "Failed to delete listing.",
        "error"
      );
    } finally {
      setDeleteBusy(false);
    }
  };

  if (loading) {
    return (
      <div className="mx-auto max-w-5xl px-4 py-12">
        <div className="h-96 animate-pulse rounded-2xl bg-slate-200/70" />
      </div>
    );
  }

  if (error || !product) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-16 text-center">
        <p className="text-lg font-semibold text-slate-900">
          {error || "Product not found"}
        </p>
        <Link
          href="/products"
          className="mt-4 inline-flex items-center gap-1.5 text-sm font-medium text-indigo-600 hover:text-indigo-700"
        >
          <ArrowLeft className="h-4 w-4" />
          Back to marketplace
        </Link>
      </div>
    );
  }

  const isOwner = user?.id === product.seller_id;
  const canPurchase = product.status === "ACTIVE" && !isOwner;

  return (
    <div className="mx-auto max-w-5xl px-4 py-10 sm:px-6 lg:px-8">
      <Link
        href="/products"
        className="mb-6 inline-flex items-center gap-1.5 text-sm font-medium text-slate-600 hover:text-slate-900"
      >
        <ArrowLeft className="h-4 w-4" />
        Back to listings
      </Link>

      <div className="grid grid-cols-1 gap-8 rounded-2xl border border-slate-200 bg-white p-6 shadow-sm lg:grid-cols-2 lg:p-8">
        {/* Image */}
        <div className="aspect-[4/3] overflow-hidden rounded-xl bg-slate-100">
          {!imgError && product.image_url ? (
            // eslint-disable-next-line @next/next/no-img-element
            <img
              src={product.image_url}
              alt={product.title}
              onError={() => setImgError(true)}
              className="h-full w-full object-cover"
            />
          ) : (
            <div className="flex h-full w-full flex-col items-center justify-center gap-2 text-slate-400">
              <ImageOff className="h-10 w-10" />
              <span className="text-sm">No image available</span>
            </div>
          )}
        </div>

        {/* Details */}
        <div className="flex flex-col">
          <div className="flex flex-wrap items-center gap-2">
            <span className="rounded-full bg-indigo-50 px-3 py-0.5 text-xs font-medium text-indigo-700">
              {product.category?.name || "General"}
            </span>
            <span className="rounded-full bg-slate-100 px-3 py-0.5 text-xs font-medium text-slate-700">
              {formatCondition(product.condition)}
            </span>
            <span
              className={`rounded-full px-3 py-0.5 text-xs font-medium ring-1 ${statusColorClass(
                product.status
              )}`}
            >
              {product.status}
            </span>
          </div>

          <h1 className="mt-3 text-2xl font-bold text-slate-900 sm:text-3xl">
            {product.title}
          </h1>

          <p className="mt-2 text-3xl font-bold text-indigo-600">
            {formatPrice(product.price)}
          </p>

          <p className="mt-4 whitespace-pre-line text-sm leading-relaxed text-slate-600">
            {product.description}
          </p>

          <div className="mt-6 flex items-center gap-3 rounded-lg border border-slate-200 bg-slate-50 p-3 text-sm">
            <UserIcon className="h-5 w-5 text-slate-400" />
            <div>
              <p className="font-medium text-slate-900">
                Seller: {product.seller?.name || "Community Member"}
              </p>
              <p className="text-xs text-slate-500">
                Listed on {formatDate(product.created_at)}
              </p>
            </div>
          </div>

          {/* Actions */}
          <div className="mt-auto pt-6">
            {isOwner ? (
              <div className="flex gap-3">
                {product.status !== "SOLD" && (
                  <>
                    <Link
                      href={`/products/${product.id}/edit`}
                      className="inline-flex flex-1 items-center justify-center gap-2 rounded-lg border border-slate-300 bg-white px-4 py-2.5 text-sm font-semibold text-slate-700 hover:bg-slate-50"
                    >
                      <Edit className="h-4 w-4" />
                      Edit Listing
                    </Link>
                    <button
                      type="button"
                      onClick={handleDelete}
                      disabled={deleteBusy}
                      className="inline-flex items-center justify-center gap-2 rounded-lg border border-red-200 bg-red-50 px-4 py-2.5 text-sm font-semibold text-red-700 hover:bg-red-100 disabled:opacity-60"
                    >
                      <Trash2 className="h-4 w-4" />
                      Delete
                    </button>
                  </>
                )}
              </div>
            ) : (
              <div className="space-y-3">
                <div className="flex gap-3">
                  <button
                    type="button"
                    onClick={handlePurchase}
                    disabled={!canPurchase || purchaseBusy}
                    className="inline-flex flex-1 items-center justify-center gap-2 rounded-lg bg-indigo-600 px-5 py-3 text-sm font-semibold text-white shadow-sm hover:bg-indigo-700 disabled:cursor-not-allowed disabled:bg-slate-300"
                  >
                    <ShoppingCart className="h-4 w-4" />
                    {product.status !== "ACTIVE"
                      ? `Unavailable (${product.status})`
                      : purchaseBusy
                      ? "Processing..."
                      : "Simulated Purchase"}
                  </button>

                  {product.status === "ACTIVE" && (
                    <button
                      type="button"
                      onClick={handleWishlistToggle}
                      disabled={wishlistBusy}
                      aria-label={
                        inWishlist ? "Remove from wishlist" : "Add to wishlist"
                      }
                      className={`inline-flex items-center justify-center gap-1.5 rounded-lg border px-4 py-3 text-sm font-medium transition ${
                        inWishlist
                          ? "border-rose-200 bg-rose-50 text-rose-700 hover:bg-rose-100"
                          : "border-slate-300 bg-white text-slate-700 hover:bg-slate-50"
                      }`}
                    >
                      <Heart
                        className={`h-4 w-4 ${inWishlist ? "fill-rose-500" : ""}`}
                      />
                      {inWishlist ? "Saved" : "Save"}
                    </button>
                  )}
                </div>
                <p className="text-xs text-slate-500">
                  Simulated checkout only — no real payment is charged.
                </p>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

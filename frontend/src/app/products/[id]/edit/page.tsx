"use client";

import React, { useEffect, useState } from "react";
import { useParams, useRouter } from "next/navigation";
import { api, ApiError } from "@/lib/api";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import type { Product } from "@/types/api";
import { ProductForm } from "@/components/forms/ProductForm";

export default function EditProductPage() {
  const params = useParams<{ id: string }>();
  const router = useRouter();
  const { user, loading: authLoading } = useAuth();
  const { toast } = useToast();

  const [product, setProduct] = useState<Product | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!authLoading && !user) {
      router.replace("/login");
      return;
    }
    if (!user) return;

    api.products
      .getById(params.id)
      .then(({ data }) => {
        if (data.seller_id !== user.id) {
          setError("You can only edit your own listings.");
        } else {
          setProduct(data);
        }
      })
      .catch((err) =>
        setError(err instanceof ApiError ? err.message : "Product not found.")
      )
      .finally(() => setLoading(false));
  }, [authLoading, user, params.id, router]);

  if (authLoading || loading) {
    return (
      <div className="mx-auto max-w-2xl px-4 py-12 text-sm text-slate-500">
        Loading listing...
      </div>
    );
  }

  if (error || !product) {
    return (
      <div className="mx-auto max-w-2xl px-4 py-12 text-center text-sm text-red-700">
        {error || "Listing not found."}
      </div>
    );
  }

  return (
    <div className="mx-auto max-w-2xl px-4 py-10 sm:px-6">
      <div className="rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
        <h1 className="text-2xl font-bold text-slate-900">Edit Listing</h1>
        <div className="mt-6">
          <ProductForm
            initial={product}
            submitLabel="Save Changes"
            onSubmit={async (payload) => {
              await api.products.update(product.id, payload);
              toast("Listing updated!", "success");
              router.push(`/products/${product.id}`);
            }}
          />
        </div>
      </div>
    </div>
  );
}

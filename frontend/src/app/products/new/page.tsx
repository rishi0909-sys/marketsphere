"use client";

import React, { useEffect } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { api } from "@/lib/api";
import { ProductForm } from "@/components/forms/ProductForm";

export default function NewProductPage() {
  const { user, loading } = useAuth();
  const { toast } = useToast();
  const router = useRouter();

  useEffect(() => {
    if (!loading && !user) {
      router.replace("/login");
    }
  }, [loading, user, router]);

  if (loading || !user) {
    return (
      <div className="mx-auto max-w-2xl px-4 py-12 text-sm text-slate-500">
        Checking authentication...
      </div>
    );
  }

  return (
    <div className="mx-auto max-w-2xl px-4 py-10 sm:px-6">
      <div className="rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
        <h1 className="text-2xl font-bold text-slate-900">Create a Listing</h1>
        <p className="mt-1 text-sm text-slate-600">
          List an item for sale on MarketSphere.
        </p>

        <div className="mt-6">
          <ProductForm
            submitLabel="Publish Listing"
            onSubmit={async (payload) => {
              const { data } = await api.products.create(payload);
              toast("Listing published!", "success");
              router.push(`/products/${data.id}`);
            }}
          />
        </div>
      </div>
    </div>
  );
}

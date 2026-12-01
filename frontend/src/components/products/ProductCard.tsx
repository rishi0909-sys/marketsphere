"use client";

import React, { useState } from "react";
import Link from "next/link";
import { ImageOff } from "lucide-react";
import type { Product } from "@/types/api";
import { formatCondition, formatPrice, statusColorClass } from "@/lib/format";

interface ProductCardProps {
  product: Product;
}

export function ProductCard({ product }: ProductCardProps) {
  const [imgError, setImgError] = useState(false);

  return (
    <Link
      href={`/products/${product.id}`}
      className="group flex flex-col overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm transition hover:-translate-y-0.5 hover:shadow-md"
    >
      <div className="relative aspect-[4/3] w-full overflow-hidden bg-slate-100">
        {!imgError && product.image_url ? (
          // eslint-disable-next-line @next/next/no-img-element
          <img
            src={product.image_url}
            alt={product.title}
            onError={() => setImgError(true)}
            className="h-full w-full object-cover transition duration-300 group-hover:scale-105"
          />
        ) : (
          <div className="flex h-full w-full flex-col items-center justify-center gap-2 text-slate-400">
            <ImageOff className="h-8 w-8" />
            <span className="text-xs">No image available</span>
          </div>
        )}
        <span
          className={`absolute right-2.5 top-2.5 rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ${statusColorClass(
            product.status
          )}`}
        >
          {product.status}
        </span>
      </div>

      <div className="flex flex-1 flex-col p-4">
        <div className="mb-1 flex items-center justify-between gap-2 text-xs text-slate-500">
          <span className="truncate">{product.category?.name || "General"}</span>
          <span className="shrink-0 rounded bg-slate-100 px-2 py-0.5 font-medium text-slate-700">
            {formatCondition(product.condition)}
          </span>
        </div>

        <h3 className="line-clamp-1 text-base font-semibold text-slate-900 group-hover:text-indigo-600">
          {product.title}
        </h3>

        <p className="mt-1 line-clamp-2 text-sm text-slate-600">
          {product.description}
        </p>

        <div className="mt-auto flex items-center justify-between pt-4">
          <span className="text-lg font-bold text-slate-900">
            {formatPrice(product.price)}
          </span>
          {product.seller?.name && (
            <span className="truncate text-xs text-slate-500">
              by {product.seller.name}
            </span>
          )}
        </div>
      </div>
    </Link>
  );
}

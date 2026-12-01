import React from "react";
import Link from "next/link";
import { Store } from "lucide-react";

export function Footer() {
  return (
    <footer className="mt-auto border-t border-slate-200 bg-white">
      <div className="mx-auto flex max-w-7xl flex-col items-center justify-between gap-4 px-4 py-8 sm:flex-row sm:px-6 lg:px-8">
        <div className="flex items-center gap-2 text-sm text-slate-600">
          <Store className="h-4 w-4 text-indigo-600" />
          <span className="font-semibold text-slate-900">MarketSphere</span>
          <span>— Peer-to-Peer Marketplace MVP (Simulated Checkout)</span>
        </div>
        <div className="flex items-center gap-6 text-sm text-slate-500">
          <Link href="/products" className="hover:text-slate-900">
            Browse
          </Link>
          <Link href="/products/new" className="hover:text-slate-900">
            Sell
          </Link>
          <Link href="/orders" className="hover:text-slate-900">
            Orders
          </Link>
        </div>
      </div>
    </footer>
  );
}

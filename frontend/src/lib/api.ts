import type {
  AdminStats,
  APIResponse,
  AuthPayload,
  Category,
  CreateProductPayload,
  Order,
  PaginationMeta,
  Product,
  ProductQueryParams,
  ProductStatus,
  UpdateProductPayload,
  User,
  WishlistItem,
} from "@/types/api";

const API_BASE_URL =
  process.env.NEXT_PUBLIC_API_URL?.replace(/\/+$/, "") ||
  "http://localhost:8080/api/v1";

export const TOKEN_STORAGE_KEY = "marketsphere_access_token";

/**
 * MVP Token Storage Note:
 * The Go backend currently uses stateless Bearer JWT authentication via the
 * Authorization header. For this MVP, the token is persisted in localStorage.
 * In a production deployment, migrating to HttpOnly, Secure, SameSite cookies
 * with CSRF protection is recommended to mitigate XSS token theft.
 */
export function getStoredToken(): string | null {
  if (typeof window === "undefined") return null;
  return window.localStorage.getItem(TOKEN_STORAGE_KEY);
}

export function setStoredToken(token: string): void {
  if (typeof window === "undefined") return;
  window.localStorage.setItem(TOKEN_STORAGE_KEY, token);
}

export function clearStoredToken(): void {
  if (typeof window === "undefined") return;
  window.localStorage.removeItem(TOKEN_STORAGE_KEY);
}

export class ApiError extends Error {
  status: number;
  details?: unknown;

  constructor(status: number, message: string, details?: unknown) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.details = details;
  }
}

interface RequestOptions {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: unknown;
  auth?: boolean;
}

async function request<T>(
  path: string,
  options: RequestOptions = {}
): Promise<{ data: T; meta?: PaginationMeta }> {
  const { method = "GET", body, auth = false } = options;

  const headers: Record<string, string> = {
    Accept: "application/json",
  };

  if (body !== undefined) {
    headers["Content-Type"] = "application/json";
  }

  if (auth) {
    const token = getStoredToken();
    if (token) {
      headers["Authorization"] = `Bearer ${token}`;
    }
  }

  let response: Response;
  try {
    response = await fetch(`${API_BASE_URL}${path}`, {
      method,
      headers,
      body: body !== undefined ? JSON.stringify(body) : undefined,
      cache: "no-store",
    });
  } catch {
    throw new ApiError(0, "Unable to reach the MarketSphere API server.");
  }

  let payload: APIResponse<T> | null = null;
  try {
    payload = (await response.json()) as APIResponse<T>;
  } catch {
    if (!response.ok) {
      throw new ApiError(response.status, `Request failed (${response.status})`);
    }
  }

  if (!response.ok || !payload?.success) {
    if (response.status === 401) {
      clearStoredToken();
    }
    const message =
      payload?.error?.message || `Request failed with status ${response.status}`;
    throw new ApiError(response.status, message, payload?.error?.details);
  }

  return {
    data: payload.data as T,
    meta: payload.meta,
  };
}

export const api = {
  auth: {
    register: (input: { name: string; email: string; password: string }) =>
      request<AuthPayload>("/auth/register", { method: "POST", body: input }),
    login: (input: { email: string; password: string }) =>
      request<AuthPayload>("/auth/login", { method: "POST", body: input }),
    me: () => request<User>("/auth/me", { auth: true }),
  },

  categories: {
    list: () => request<Category[]>("/categories"),
  },

  products: {
    list: (params: ProductQueryParams = {}) => {
      const qs = new URLSearchParams();
      if (params.search) qs.set("search", params.search);
      if (params.category_id) qs.set("category_id", params.category_id);
      if (params.min_price) qs.set("min_price", params.min_price);
      if (params.max_price) qs.set("max_price", params.max_price);
      if (params.sort) qs.set("sort", params.sort);
      if (params.page) qs.set("page", String(params.page));
      if (params.limit) qs.set("limit", String(params.limit));
      const query = qs.toString();
      return request<Product[]>(`/products${query ? `?${query}` : ""}`);
    },
    getById: (id: string) => request<Product>(`/products/${id}`),
    create: (payload: CreateProductPayload) =>
      request<Product>("/products", {
        method: "POST",
        body: payload,
        auth: true,
      }),
    update: (id: string, payload: UpdateProductPayload) =>
      request<Product>(`/products/${id}`, {
        method: "PUT",
        body: payload,
        auth: true,
      }),
    delete: (id: string) =>
      request<{ deleted: boolean }>(`/products/${id}`, {
        method: "DELETE",
        auth: true,
      }),
  },

  wishlist: {
    list: () => request<WishlistItem[]>("/wishlist", { auth: true }),
    add: (productId: string) =>
      request<WishlistItem>(`/wishlist/${productId}`, {
        method: "POST",
        auth: true,
      }),
    remove: (productId: string) =>
      request<{ removed: boolean }>(`/wishlist/${productId}`, {
        method: "DELETE",
        auth: true,
      }),
  },

  orders: {
    create: (productId: string) =>
      request<Order>("/orders", {
        method: "POST",
        body: { product_id: productId },
        auth: true,
      }),
    listPurchases: () => request<Order[]>("/orders/purchases", { auth: true }),
    listSales: () => request<Order[]>("/orders/sales", { auth: true }),
  },

  admin: {
    getStats: () => request<AdminStats>("/admin/stats", { auth: true }),
    listProducts: (params: { status?: string; search?: string; page?: number; limit?: number } = {}) => {
      const qs = new URLSearchParams();
      if (params.status) qs.set("status", params.status);
      if (params.search) qs.set("search", params.search);
      if (params.page) qs.set("page", String(params.page));
      if (params.limit) qs.set("limit", String(params.limit));
      const query = qs.toString();
      return request<Product[]>(`/admin/products${query ? `?${query}` : ""}`, {
        auth: true,
      });
    },
    updateProductStatus: (id: string, status: ProductStatus) =>
      request<Product>(`/admin/products/${id}/status`, {
        method: "PATCH",
        body: { status },
        auth: true,
      }),
  },
};

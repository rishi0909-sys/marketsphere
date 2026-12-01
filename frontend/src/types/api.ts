export type UserRole = "USER" | "ADMIN";

export type ProductCondition = "NEW" | "LIKE_NEW" | "GOOD" | "FAIR";

export type ProductStatus = "ACTIVE" | "SOLD" | "ARCHIVED";

export type OrderStatus = "COMPLETED" | "CANCELLED";

export interface User {
  id: string;
  name: string;
  email: string;
  role: UserRole;
  created_at: string;
  updated_at: string;
}

export interface Category {
  id: string;
  name: string;
  created_at: string;
}

export interface Product {
  id: string;
  seller_id: string;
  seller?: User;
  category_id: string;
  category?: Category;
  title: string;
  description: string;
  price: string;
  image_url: string;
  condition: ProductCondition;
  status: ProductStatus;
  created_at: string;
  updated_at: string;
}

export interface WishlistItem {
  id: string;
  user_id: string;
  product_id: string;
  product?: Product;
  created_at: string;
}

export interface Order {
  id: string;
  buyer_id: string;
  buyer?: User;
  seller_id: string;
  seller?: User;
  product_id: string;
  product?: Product;
  amount: string;
  status: OrderStatus;
  created_at: string;
}

export interface AdminStats {
  total_users: number;
  total_active_products: number;
  total_sold_products: number;
  total_orders: number;
}

export interface PaginationMeta {
  page: number;
  limit: number;
  total: number;
  total_pages: number;
}

export interface APIResponse<T> {
  success: boolean;
  data?: T;
  meta?: PaginationMeta;
  error?: {
    message: string;
    details?: unknown;
  };
}

export interface AuthPayload {
  access_token: string;
  user: User;
}

export interface ProductQueryParams {
  search?: string;
  category_id?: string;
  min_price?: string;
  max_price?: string;
  sort?: "newest" | "price_asc" | "price_desc";
  page?: number;
  limit?: number;
}

export interface CreateProductPayload {
  title: string;
  description: string;
  price: string;
  category_id: string;
  image_url: string;
  condition: ProductCondition;
}

export interface UpdateProductPayload {
  title?: string;
  description?: string;
  price?: string;
  category_id?: string;
  image_url?: string;
  condition?: ProductCondition;
  status?: ProductStatus;
}

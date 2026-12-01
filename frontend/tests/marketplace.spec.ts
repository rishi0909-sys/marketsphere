import { test, expect } from "@playwright/test";

/**
 * End-to-End Marketplace Suite
 *
 * Prerequisites:
 * 1. PostgreSQL running and migrated with seeded categories + admin account:
 *    SEED_ADMIN_EMAIL (default: admin@marketsphere.local)
 *    SEED_ADMIN_PASSWORD (default: AdminPassword123!)
 * 2. Go backend running on http://localhost:8080
 * 3. Next.js frontend running on http://localhost:3000
 */

const ADMIN_EMAIL = process.env.E2E_ADMIN_EMAIL || "admin@marketsphere.local";
const ADMIN_PASSWORD = process.env.E2E_ADMIN_PASSWORD || "AdminPassword123!";

test.describe("MarketSphere E2E", () => {
  const runId = Date.now();
  const sellerEmail = `seller_${runId}@e2e.local`;
  const buyerEmail = `buyer_${runId}@e2e.local`;
  const password = "TestPassword123!";
  const productTitle = `E2E Mechanical Keyboard ${runId}`;
  const modProductTitle = `E2E Moderation Item ${runId}`;

  test("1. Homepage loads with branding and search", async ({ page }) => {
    await page.goto("/");
    await expect(page.getByRole("link", { name: "MarketSphere" })).toBeVisible();
    await expect(page.getByLabel("Search marketplace products")).toBeVisible();
  });

  test("2-5. Seller registers, creates listing, searches, and views detail", async ({
    page,
  }) => {
    // Register seller
    await page.goto("/register");
    await page.getByLabel("Full name").fill("E2E Seller");
    await page.getByLabel("Email address").fill(sellerEmail);
    await page.getByLabel("Password").fill(password);
    await page.getByRole("button", { name: "Create account" }).click();
    await expect(page).toHaveURL(/\/products/);

    // Create product listing
    await page.goto("/products/new");
    await page.getByLabel("Title").fill(productTitle);
    await page
      .getByLabel("Description")
      .fill("Tactile 75% mechanical keyboard in like-new condition.");
    await page.getByLabel("Price (USD)").fill("149.99");
    await page.getByLabel("Image URL").fill("https://example.local/keyboard.png");
    await page.getByRole("button", { name: "Publish Listing" }).click();
    await expect(page.getByRole("heading", { name: productTitle })).toBeVisible();

    // Create second listing for admin moderation test
    await page.goto("/products/new");
    await page.getByLabel("Title").fill(modProductTitle);
    await page
      .getByLabel("Description")
      .fill("Item created specifically for admin moderation testing.");
    await page.getByLabel("Price (USD)").fill("25.00");
    await page.getByLabel("Image URL").fill("https://example.local/item.png");
    await page.getByRole("button", { name: "Publish Listing" }).click();
    await expect(
      page.getByRole("heading", { name: modProductTitle })
    ).toBeVisible();

    // Product listing & search
    await page.goto("/products");
    await page.getByLabel("Search products by title").fill(productTitle);
    await page.getByRole("button", { name: "Apply" }).click();
    await expect(page.getByText(productTitle)).toBeVisible();

    // Navigate to product detail
    await page.getByText(productTitle).first().click();
    await expect(page.getByRole("heading", { name: productTitle })).toBeVisible();
  });

  test("6-9. Buyer registers, uses wishlist, purchases item, checks history, and is blocked from admin", async ({
    page,
  }) => {
    // Register buyer
    await page.goto("/register");
    await page.getByLabel("Full name").fill("E2E Buyer");
    await page.getByLabel("Email address").fill(buyerEmail);
    await page.getByLabel("Password").fill(password);
    await page.getByRole("button", { name: "Create account" }).click();
    await expect(page).toHaveURL(/\/products/);

    // Admin route protection for normal user
    await page.goto("/admin");
    await expect(page.getByText("Admin Access Required")).toBeVisible();

    // Find product & open detail
    await page.goto("/products");
    await page.getByLabel("Search products by title").fill(productTitle);
    await page.getByRole("button", { name: "Apply" }).click();
    await page.getByText(productTitle).first().click();

    // Wishlist add & remove
    await page.getByRole("button", { name: "Add to wishlist" }).click();
    await expect(
      page.getByRole("button", { name: "Remove from wishlist" })
    ).toBeVisible();

    await page.goto("/wishlist");
    await expect(page.getByText(productTitle)).toBeVisible();
    await page.getByRole("button", { name: "Remove from wishlist" }).click();
    await expect(page.getByText("Your wishlist is empty")).toBeVisible();

    // Simulated purchase
    await page.goto("/products");
    await page.getByLabel("Search products by title").fill(productTitle);
    await page.getByRole("button", { name: "Apply" }).click();
    await page.getByText(productTitle).first().click();

    page.once("dialog", (dialog) => dialog.accept());
    await page.getByRole("button", { name: "Simulated Purchase" }).click();

    // Purchase history
    await expect(page).toHaveURL(/\/orders/);
    await expect(page.getByText(productTitle)).toBeVisible();
  });

  test("10. Admin logs in and archives a product", async ({ page }) => {
    await page.goto("/login");
    await page.getByLabel("Email address").fill(ADMIN_EMAIL);
    await page.getByLabel("Password").fill(ADMIN_PASSWORD);
    await page.getByRole("button", { name: "Sign in" }).click();

    await expect(page).toHaveURL(/\/admin/);
    await expect(
      page.getByRole("heading", { name: "Admin Dashboard" })
    ).toBeVisible();

    const row = page.locator("tr", { hasText: modProductTitle });
    await expect(row).toBeVisible();

    page.once("dialog", (dialog) => dialog.accept());
    await row.getByRole("button", { name: "Archive" }).click();
    await expect(row.getByText("ARCHIVED")).toBeVisible();
  });
});

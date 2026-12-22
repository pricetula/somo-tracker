import { test, expect } from "@playwright/test";

test("students add dialog opens as overlay and full page on reload", async ({ page }) => {
  // Navigate to the students list page.
  await page.goto("/students");

  // Wait for the DataTable to render (the Add button should appear).
  await expect(page.getByRole("link", { name: /^Add$/ })).toBeVisible();

  // Click the + Add button — this navigates to /students/add,
  // which the @overlay slot intercepts as a dialog.
  await page.getByRole("link", { name: /^Add$/ }).click();

  // Expect the overlay dialog to open.
  await expect(page.getByRole("dialog")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Create student" })).toBeVisible();

  // Reload the page — hard refresh skips interception and renders the full page.
  await page.reload();

  // Expect the full page to load (not the overlay dialog).
  await expect(page.getByRole("heading", { name: "Create student" })).toBeVisible();
  await expect(page.getByRole("dialog")).not.toBeVisible();
  await expect(page.getByRole("heading", { name: "Students" })).toBeVisible();
});

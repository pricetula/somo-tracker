/**
 * Default for the `children` parallel slot under the (authorized) layout.
 *
 * Public routes (/login, /onboarding) are matched by the overlay catch-all
 * route but do not render inside the (authorized) shell, so they have no
 * `children` page. This default keeps strict route matching satisfied without
 * rendering anything for those public routes. Authenticated routes always
 * provide their own `children` page, so this default is effectively unused
 * for them.
 */
export default function AuthorizedChildrenDefault() {
  return null;
}

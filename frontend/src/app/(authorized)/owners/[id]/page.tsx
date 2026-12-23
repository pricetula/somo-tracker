import { OwnerDetailClient } from "@/features/owners/components/owner-detail-client";

export default async function OwnerDetailPage({
  params,
}: Readonly<{
  params: Promise<{ id: string }>;
}>) {
  const { id } = await params;
  return <OwnerDetailClient id={id} />;
}

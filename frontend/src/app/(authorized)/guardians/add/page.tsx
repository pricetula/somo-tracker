import { GuardiansAddView } from "@/features/guardians";

export default function GuardiansAddPage() {
  return (
    <div className="space-y-6">
      <header className="space-y-1">
        <h1 className="text-2xl font-semibold">Create guardian</h1>
        <p className="text-muted-foreground">
          Add a new guardian to your school.
        </p>
      </header>
      <GuardiansAddView exitHref="/guardians" />
    </div>
  );
}

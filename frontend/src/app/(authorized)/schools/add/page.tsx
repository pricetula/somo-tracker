import { SchoolsAddView } from "@/features/schools";

export default function SchoolsAddPage() {
  return (
    <div className="space-y-6">
      <header className="space-y-1">
        <h1 className="text-2xl font-semibold">Create school</h1>
        <p className="text-muted-foreground">
          Add a new school to your organization.
        </p>
      </header>
      <SchoolsAddView exitHref="/schools" />
    </div>
  );
}

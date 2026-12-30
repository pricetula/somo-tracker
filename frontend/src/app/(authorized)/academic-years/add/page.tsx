import { AcademicYearTermsAddView } from "@/features/academic-years";

export default function AcademicYearAddPage() {
  return (
    <div className="space-y-6">
      <header className="space-y-1">
        <h1 className="text-2xl font-semibold">Create academic year</h1>
        <p className="text-muted-foreground">
          Add a new academic year with its terms.
        </p>
      </header>
      <AcademicYearTermsAddView exitHref="/academic-years" />
    </div>
  );
}

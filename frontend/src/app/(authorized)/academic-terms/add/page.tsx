import { AcademicTermAddView } from "@/features/academic-terms";

export default function AcademicTermAddPage() {
  return (
    <div className="space-y-6">
      <header className="space-y-1">
        <h1 className="text-2xl font-semibold">Create academic term</h1>
        <p className="text-muted-foreground">
          Add a new academic term for your school.
        </p>
      </header>
      <AcademicTermAddView exitHref="/academic-terms" />
    </div>
  );
}

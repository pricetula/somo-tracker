import { TeachersAddView } from "@/features/teachers";

export default function TeachersAddPage() {
  return (
    <div className="space-y-6">
      <header className="space-y-1">
        <h1 className="text-2xl font-semibold">Create teacher</h1>
        <p className="text-muted-foreground">
          Add a new teacher to your school.
        </p>
      </header>
      <TeachersAddView exitHref="/teachers" />
    </div>
  );
}

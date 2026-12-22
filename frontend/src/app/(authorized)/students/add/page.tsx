import { StudentsAddView } from "@/features/students";

export default function StudentsAddPage() {
  return (
    <div className="space-y-6">
      <header className="space-y-1">
        <h1 className="text-2xl font-semibold">Create student</h1>
        <p className="text-muted-foreground">
          Add a new learner to your school.
        </p>
      </header>
      <StudentsAddView exitHref="/students" />
    </div>
  );
}

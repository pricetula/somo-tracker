import { ClassesAddView } from "@/features/classes";

export default function ClassesAddPage() {
  return (
    <div className="space-y-6">
      <header className="space-y-1">
        <h1 className="text-2xl font-semibold">Create class</h1>
        <p className="text-muted-foreground">
          Add a new class to your school.
        </p>
      </header>
      <ClassesAddView exitHref="/classes" />
    </div>
  );
}

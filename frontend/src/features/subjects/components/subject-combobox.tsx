"use client";

import { Controller, useFormContext } from "react-hook-form";
import { Label } from "@/components/ui/label";
import {
  Combobox,
  ComboboxContent,
  ComboboxInput,
  ComboboxItem,
  ComboboxList,
} from "@/components/ui/combobox";
import type { SchoolSubjectWithLevel } from "../types/subjects";

interface SubjectComboboxProps {
  name: string;
  label?: string;
  disabled?: boolean;
  subjects: SchoolSubjectWithLevel[];
  placeholder?: string;
  filterByLevel?: string; // Optional education level ID to filter subjects
}

/**
 * Subject selection combobox wired to react-hook-form via Controller.
 * Parent form provides useForm context.
 */
export function SubjectCombobox({
  name,
  label,
  disabled,
  subjects,
  placeholder = "Select a subject",
  filterByLevel,
}: SubjectComboboxProps) {
  const { control } = useFormContext();

  const filteredSubjects = filterByLevel
    ? subjects.filter((s) => s.educationLevelId === filterByLevel)
    : subjects;

  return (
    <>
      {label && <Label htmlFor={name}>{label}</Label>}
      <Controller
        control={control}
        name={name}
        render={({ field }) => (
          <Combobox
            value={field.value ?? undefined}
            onValueChange={field.onChange}
            disabled={disabled}
            itemToStringLabel={(value) => {
              if (value == null) {
                return "";
              }
              const subject = filteredSubjects.find((s) => s.id === value);
              return subject ? subject.name : String(value);
            }}
          >
            <ComboboxInput placeholder={placeholder} disabled={disabled} />
            <ComboboxContent>
              <ComboboxList>
                {filteredSubjects.map((subject) => (
                  <ComboboxItem key={subject.id} value={subject.id}>
                    {subject.name} ({subject.code}){subject.levelName && ` — ${subject.levelName}`}
                  </ComboboxItem>
                ))}
              </ComboboxList>
            </ComboboxContent>
          </Combobox>
        )}
      />
    </>
  );
}
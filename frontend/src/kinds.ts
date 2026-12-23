import { CreditCard, IdCard, KeyRound, type LucideIcon, NotebookPen, Wifi } from "lucide-react";
import type { Fields } from "../bindings/localpass/internal/vault";

type Kind = {
  name: string;
  plural: string;
  icon: LucideIcon;
  main?: "password" | "number"; // what Enter copies
  fields: Partial<Record<keyof Fields, string>>;
};

// kinds says which fields each kind of entry has, in the order on the page, and
// what they are called there. Every kind also has a title, a folder and notes.
export const kinds: Record<string, Kind> = {
  login: {
    name: "Login",
    plural: "Logins",
    icon: KeyRound,
    main: "password",
    fields: { url: "Website", username: "Username", password: "Password", totp: "One-time code" },
  },
  card: {
    name: "Card",
    plural: "Cards",
    icon: CreditCard,
    main: "number",
    fields: { username: "Name on the card", number: "Card number", expires: "Expires", code: "Security code", pin: "PIN" },
  },
  wifi: {
    name: "Wi-Fi",
    plural: "Wi-Fi",
    icon: Wifi,
    main: "password",
    fields: { username: "Network name", password: "Password" },
  },
  document: {
    name: "Document",
    plural: "Documents",
    icon: IdCard,
    main: "number",
    fields: { username: "Full name", number: "Document number", expires: "Expires" },
  },
  note: { name: "Note", plural: "Notes", icon: NotebookPen, fields: {} },
};

// fieldName is the name of a field in the middle of a sentence.
export function fieldName(kind: string, field: string) {
  const name = kinds[kind].fields[field as keyof Fields] ?? field;
  return name === name.toUpperCase() ? name : name.charAt(0).toLowerCase() + name.slice(1);
}

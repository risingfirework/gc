import type { SchoolMember } from "./api";

export async function buildSchoolMemberExport(members: SchoolMember[], kind: "teachers" | "students") {
  const selected = members.filter((member) => member.status === "active" && member.role === (kind === "teachers" ? "teacher" : "student"));
  if (selected.length === 0) return null;
  const { default: ExcelJS } = await import("exceljs");
  const workbook = new ExcelJS.Workbook();
  const sheet = workbook.addWorksheet(kind === "teachers" ? "Guru aktif" : "Siswa aktif");
  sheet.columns = [
    { header: "Nama", key: "name", width: 35 },
    { header: "Email", key: "email", width: 40 },
    { header: "Status", key: "status", width: 16 },
  ];
  selected.forEach((member) => sheet.addRow({ name: member.name ?? "", email: member.email ?? "", status: "Aktif" }));
  return workbook.xlsx.writeBuffer();
}

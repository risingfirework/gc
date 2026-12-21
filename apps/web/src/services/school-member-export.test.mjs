import assert from "node:assert/strict";
import test from "node:test";
import ExcelJS from "exceljs";
import { buildSchoolMemberExport } from "./school-member-export.ts";

test("exports only active members of the selected role as Excel", async () => {
  const members = [
    { id: "1", user_id: "1", role: "student", status: "active", name: "=Example", email: "student@example.test" },
    { id: "2", user_id: "2", role: "teacher", status: "active", name: "Guru", email: "teacher@example.test" },
    { id: "3", user_id: "3", role: "student", status: "suspended", name: "Inactive" },
  ];
  for (const [kind, sheetName, name] of [["students", "Siswa aktif", "=Example"], ["teachers", "Guru aktif", "Guru"]]) {
    const data = await buildSchoolMemberExport(members, kind);
    assert.ok(data);
    const workbook = new ExcelJS.Workbook();
    await workbook.xlsx.load(data);
    const sheet = workbook.getWorksheet(sheetName);
    assert.ok(sheet);
    assert.deepEqual(sheet.getRow(1).values.slice(1), ["Nama", "Email", "Status"]);
    assert.equal(sheet.rowCount, 2);
    assert.equal(sheet.getCell("A2").value, name);
    assert.equal(sheet.getCell("C2").value, "Aktif");
  }
  assert.equal(await buildSchoolMemberExport([], "students"), null);
});

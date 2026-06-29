const API_URL = "http://localhost:8080";

type Company = {
  id: string;
  name: string;
};

type Employee = {
  id: string;
  employee_number: string;
  name: string;
  email: string | null;
  basic_salary: string;
  status: string;
};

async function getCompanies(): Promise<Company[]> {
  const res = await fetch(`${API_URL}/companies`, {
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch companies");
  }

  return res.json();
}

async function getEmployees(companyId: string): Promise<Employee[]> {
  const res = await fetch(`${API_URL}/companies/${companyId}/employees`, {
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch employees");
  }

  return res.json();
}

export default async function DashboardPage() {
  const companies = await getCompanies();
  const activeCompany = companies[0];
  const employees = activeCompany ? await getEmployees(activeCompany.id) : [];

  return (
    <main className="p-8">
      <h1 className="text-2xl font-bold">Payroll Lite SaaS</h1>

      <section className="mt-6">
        <h2 className="text-xl font-semibold">Company</h2>
        <p>{activeCompany?.name ?? "No company found"}</p>
      </section>

      <section className="mt-8">
        <h2 className="text-xl font-semibold">Employees</h2>

        <div className="mt-4 overflow-x-auto">
          <table className="w-full border text-sm">
            <thead>
              <tr className="border-b">
                <th className="p-2 text-left">Employee No</th>
                <th className="p-2 text-left">Name</th>
                <th className="p-2 text-left">Email</th>
                <th className="p-2 text-right">Basic Salary</th>
                <th className="p-2 text-left">Status</th>
              </tr>
            </thead>
            <tbody>
              {employees.map((employee) => (
                <tr key={employee.id} className="border-b">
                  <td className="p-2">{employee.employee_number}</td>
                  <td className="p-2">{employee.name}</td>
                  <td className="p-2">{employee.email ?? "-"}</td>
                  <td className="p-2 text-right">
                    {Number(employee.basic_salary).toLocaleString("id-ID")}
                  </td>
                  <td className="p-2">{employee.status}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>
    </main>
  );
}
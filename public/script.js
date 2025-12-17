// Глобальное состояние
let sessionToken = null;
let currentUserId = null;
let subordinates = [];

const API_BASE = "http://localhost:8080/api";

// Форматирование валюты в рублях
function formatCurrency(value) {
  try {
    return new Intl.NumberFormat("ru-RU", {
      style: "currency",
      currency: "RUB",
      maximumFractionDigits: 2,
    }).format(Number(value) || 0);
  } catch (_) {
    return `${Number(value).toFixed(2)} ₽`;
  }
}

// Инициализация приложения
document.addEventListener("DOMContentLoaded", () => {
  setupEventListeners();
  checkAuth();
});

function setupEventListeners() {
  // Форма входа
  document.getElementById("login-form").addEventListener("submit", handleLogin);

  // Кнопка выхода
  document.getElementById("logout-btn").addEventListener("click", handleLogout);

  // Кнопки вкладок
  document.querySelectorAll(".tab-btn").forEach((btn) => {
    btn.addEventListener("click", (e) => switchTab(e.target.dataset.tab));
  });

  // Генерация отчета
  document
    .getElementById("generate-report-btn")
    .addEventListener("click", generateReport);
}

function checkAuth() {
  sessionToken = localStorage.getItem("sessionToken");
  currentUserId = localStorage.getItem("currentUserId");

  if (sessionToken && currentUserId) {
    showDashboard();
    loadSubordinates();
  } else {
    showLoginPage();
  }
}

async function handleLogin(e) {
  e.preventDefault();

  const employeeId = parseInt(document.getElementById("employee-id").value);
  const password = document.getElementById("password").value;
  const errorDiv = document.getElementById("login-error");

  try {
    const response = await fetch(`${API_BASE}/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ employee_id: employeeId, password }),
    });

    const data = await response.json();

    if (data.status === "success") {
      sessionToken = data.session_token;
      currentUserId = data.employee_id;

      localStorage.setItem("sessionToken", sessionToken);
      localStorage.setItem("currentUserId", currentUserId);
      localStorage.setItem("userName", data.name);

      showDashboard();
      loadSubordinates();
    } else {
      errorDiv.textContent = data.message || "Неправильные учетные данные";
      errorDiv.classList.add("show");
    }
  } catch (error) {
    errorDiv.textContent =
      "Ошибка подключения. Пожалуйста, попробуйте еще раз.";
    errorDiv.classList.add("show");
    console.error("Ошибка входа:", error);
  }
}

function handleLogout() {
  fetch(`${API_BASE}/logout`, {
    method: "POST",
    headers: { Authorization: `Bearer ${sessionToken}` },
  }).catch((err) => console.error("Ошибка выхода:", err));

  localStorage.removeItem("sessionToken");
  localStorage.removeItem("currentUserId");
  localStorage.removeItem("userName");

  sessionToken = null;
  currentUserId = null;

  showLoginPage();
}

function showLoginPage() {
  document.getElementById("login-page").classList.add("active");
  document.getElementById("dashboard-page").classList.remove("active");
}

function showDashboard() {
  document.getElementById("login-page").classList.remove("active");
  document.getElementById("dashboard-page").classList.add("active");
  document.getElementById("user-name").textContent =
    localStorage.getItem("userName");
}

function switchTab(tabName) {
  // Скрыть все вкладки
  document.querySelectorAll(".tab-content").forEach((tab) => {
    tab.classList.remove("active");
  });
  document.querySelectorAll(".tab-btn").forEach((btn) => {
    btn.classList.remove("active");
  });

  // Показать выбранную вкладку
  document.getElementById(`${tabName}-tab`).classList.add("active");
  event.target.classList.add("active");
}

async function loadSubordinates() {
  try {
    const response = await fetch(`${API_BASE}/subordinates`, {
      method: "GET",
      headers: { Authorization: `Bearer ${sessionToken}` },
    });

    const data = await response.json();

    if (data.status === "success") {
      subordinates = data.data || [];
      displaySubordinates();
      populateReportSelect();
    }
  } catch (error) {
    console.error("Ошибка загрузки подчиненных:", error);
  }
}

function displaySubordinates() {
  const container = document.getElementById("subordinates-list");

  if (!subordinates || subordinates.length === 0) {
    container.innerHTML = '<div class="loading">Подчиненные не найдены</div>';
    return;
  }

  container.innerHTML = subordinates
    .map(
      (emp) => `
        <div class="employee-card" onclick="viewEmployeeReport(${emp.id})">
            <h3>${emp.name}</h3>
            <p><strong>ID:</strong> ${emp.id}</p>
            <p><strong class="position">${emp.position}</strong></p>
            <p><strong>Зарплата:</strong> ${formatCurrency(emp.salary)}</p>
            <p><strong>Производительность:</strong> ${emp.performance}/5.0</p>
            <p><strong>KPI:</strong> ${(emp.kpi * 100).toFixed(1)}%</p>
            <div class="efficiency">
                Рейтинг эффективности: ${emp.efficiency_score.toFixed(2)}
            </div>
        </div>
    `
    )
    .join("");
}

function populateReportSelect() {
  const select = document.getElementById("report-employee-id");
  select.innerHTML = '<option value="">-- Выберите сотрудника --</option>';

  subordinates.forEach((emp) => {
    const option = document.createElement("option");
    option.value = emp.id;
    option.textContent = `${emp.name} (${emp.position})`;
    select.appendChild(option);
  });
}

function viewEmployeeReport(employeeId) {
  document.getElementById("report-employee-id").value = employeeId;
  switchTab("report");
  generateReport();
}

async function generateReport() {
  const employeeId = document.getElementById("report-employee-id").value;
  const errorDiv = document.getElementById("report-error");
  const container = document.getElementById("report-container");
  const content = document.getElementById("report-content");

  errorDiv.classList.remove("show");

  if (!employeeId) {
    errorDiv.textContent = "Пожалуйста, выберите сотрудника";
    errorDiv.classList.add("show");
    return;
  }

  try {
    const response = await fetch(`${API_BASE}/report/${employeeId}`, {
      method: "GET",
      headers: { Authorization: `Bearer ${sessionToken}` },
    });

    const data = await response.json();

    if (data.status === "success") {
      const emp = data.employee;
      const calc = data.calculation;

      content.innerHTML = `
                <div class="report-header">
                    <h3>${emp.name}</h3>
                    <p><strong>Должность:</strong> ${emp.position}</p>
                    <p><strong>ID:</strong> ${emp.id}</p>
                </div>

                <table class="report-table">
                    <thead>
                        <tr>
                            <th>Показатель</th>
                            <th>Значение</th>
                        </tr>
                    </thead>
                    <tbody>
                        <tr>
                            <td>Зарплата</td>
                          <td>${formatCurrency(emp.salary)}</td>
                        </tr>
                        <tr>
                            <td>Оценка производительности</td>
                            <td>${emp.performance}/5.0</td>
                        </tr>
                        <tr>
                            <td>KPI индекс</td>
                            <td>${(emp.kpi * 100).toFixed(1)}%</td>
                        </tr>
                    </tbody>
                </table>

                <div style="margin-top: 30px; background: #f8f9fa; padding: 20px; border-radius: 8px; text-align: center;">
                    <div class="efficiency-score-label">Общий рейтинг эффективности</div>
                    <div class="efficiency-score">${data.efficiency_score.toFixed(
                      2
                    )}</div>
                </div>

                <div class="calculation-details">
                    <div class="calculation-item">
                        <label>KPI (в процентах)</label>
                        <div class="value">${(calc.kpi_percent ?? 0).toFixed(
                          2
                        )}%</div>
                    </div>
                    <div class="calculation-item">
                        <label>Рейтинг (performance/5 × 100)</label>
                        <div class="value">${(calc.rating_percent ?? 0).toFixed(
                          2
                        )}%</div>
                    </div>
                    <div class="calculation-item">
                        <label>Делитель (2 × зарплата)</label>
                        <div class="value">${formatCurrency(
                          calc.salary_denominator || 0
                        )}</div>
                    </div>
                    <div class="calculation-item">
                        <label>Индекс (сырая формула)</label>
                        <div class="value">${(calc.index_raw ?? 0).toFixed(
                          2
                        )}</div>
                    </div>
                </div>
            `;

      container.style.display = "block";
    } else {
      errorDiv.textContent = data.message || "Ошибка при создании отчета";
      errorDiv.classList.add("show");
    }
  } catch (error) {
    errorDiv.textContent =
      "Ошибка подключения. Пожалуйста, попробуйте еще раз.";
    errorDiv.classList.add("show");
    console.error("Ошибка отчета:", error);
  }
}

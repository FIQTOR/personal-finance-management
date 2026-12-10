# 💰 Personal Finance Management Module

A production-ready, full-stack Personal Finance Management module built with **Express.js (Sequelize ORM)** and **React 19 (TypeScript + Vite)**, featuring strict MVC modularity, multi-currency support, budget tracking, financial goals, and Excel exporting.

---

## 📸 Screenshots

| Public Landing | Transactions |
| :---: | :---: |
| ![Landing](docs/screenshots/landing.png) | ![Transactions](docs/screenshots/transactions.png) |

| Budgets | Goals |
| :---: | :---: |
| ![Budgets](docs/screenshots/budgets.png) | ![Goals](docs/screenshots/goals.png) |

| Recurring | Finance Dashboard |
| :---: | :---: |
| ![Recurring](docs/screenshots/recurring.png) | ![Dashboard](docs/screenshots/dashboard.png) |

---

## 🌟 Key Features

- 💵 **Multi-Currency Transactions**: Create, edit, filter, and track transactions with support for multiple currencies (USD, IDR, EUR, GBP).
- 🏷️ **Category Management**: Group transactions into custom income and expense categories with custom colors and icons.
- 📊 **Budget Manager**: Set category spending limits for specific date ranges with real-time visual progress and overflow alerts.
- 🎯 **Financial Goals**: Track progress towards savings targets with progress bars and milestone indicators.
- 📥 **Excel Export**: Server-side Excel generation (`GET /api/transactions/export`) using `xlsx` with date, category, and currency filters.
- 🔑 **Integrated Authentication**: Seamless integration with JWT/User model middleware.
- 🎨 **Modern Responsive UI**: Built with React 19, Redux Toolkit, Tailwind CSS v4, Lucide React, and Framer Motion.

---

## 🏗️ Architecture & Tech Stack

### 🟢 Backend (`/backend` or `/backend-go`)
- **Node (default)**: Express.js & Sequelize ORM (MySQL/MariaDB)
- **Go (alternative)**: Gin + GORM (MySQL), same `/api/...` contract
- **Modularity**: Strict `Model -> Controller/Service -> Route` separation
- **Data Export**: `xlsx`/CSV export support
- **API Response Standard**: `{ "success": true, "message": "...", "data": {} }`

### 🔵 Frontend (`/frontend`)
- **Framework & Tooling**: React 19, TypeScript, Vite
- **State Management**: Redux Toolkit (`financeSlice.ts`) & React Hooks
- **Styling & UI**: Tailwind CSS v4, Lucide React, Framer Motion
- **Types**: Strict TypeScript DTO definitions in `src/types/finance.ts`

---

## 🚀 API Endpoints

### 🏷️ Categories (`/api/categories`)
- `GET /api/categories` - List user categories
- `POST /api/categories` - Create new category
- `GET /api/categories/:id` - Get category detail
- `PUT /api/categories/:id` - Update category
- `DELETE /api/categories/:id` - Delete category

### 💳 Transactions (`/api/transactions`)
- `GET /api/transactions` - List transactions (filters: category, currency, type, start_date, end_date)
- `GET /api/transactions/export` - Export filtered transaction history to Excel (`.xlsx`)
- `POST /api/transactions` - Create transaction
- `GET /api/transactions/:id` - Get transaction detail
- `PUT /api/transactions/:id` - Update transaction
- `DELETE /api/transactions/:id` - Delete transaction

### 📊 Budgets (`/api/budgets`)
- `GET /api/budgets` - List category budget limits
- `POST /api/budgets` - Create budget limit
- `PUT /api/budgets/:id` - Update budget limit
- `DELETE /api/budgets/:id` - Delete budget limit

### 🎯 Financial Goals (`/api/goals`)
- `GET /api/goals` - List savings goals
- `POST /api/goals` - Create goal
- `PUT /api/goals/:id` - Update goal progress/target
- `DELETE /api/goals/:id` - Delete goal

---

## 💻 Quick Start

### 1. Backend Setup (Node)
```bash
cd backend
npm install
npx sequelize-cli db:migrate
npm run dev
```

### 1b. Backend Setup (Go)
```bash
cd backend-go
cp .env.example .env
# edit .env with local DB credentials
go run ./cmd/server
```

### 2. Frontend Setup
```bash
cd frontend
npm install
npm run dev
```

---

## 📝 License
Distributed under the MIT License. Developed by **[IARTY](https://iarty.id)** (support@iarty.id).

---

## ☕ Support Developer

If you find this project helpful, consider supporting the developer:

<div align="center">

<a href="https://www.buymeacoffee.com/fiqtor" target="_blank"><img src="https://cdn.buymeacoffee.com/buttons/v2/default-yellow.png" alt="Buy Me A Coffee" height="45" /></a>
&nbsp;&nbsp;
<a href="https://saweria.co/fiqtor" target="_blank"><img src="https://img.shields.io/badge/Saweria-Support_Developer-FAAD14?style=for-the-badge&logo=ko-fi&logoColor=black" alt="Saweria" height="45" /></a>

</div>

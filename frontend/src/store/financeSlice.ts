import { createSlice, createAsyncThunk } from '@reduxjs/toolkit';
import type { PayloadAction } from '@reduxjs/toolkit';
import apiClient from '@/services/apiClient';
import type { Category, Transaction, Budget, Goal, RecurringTransaction, ApiResponse, TransactionFilter } from '@/types/finance';

interface FinanceState {
  categories: Category[];
  transactions: Transaction[];
  budgets: Budget[];
  goals: Goal[];
  recurringTransactions: RecurringTransaction[];
  defaultCurrency: string;
  loading: boolean;
  error: string | null;
}

const initialState: FinanceState = {
  categories: [],
  transactions: [],
  budgets: [],
  goals: [],
  recurringTransactions: [],
  defaultCurrency: 'USD',
  loading: false,
  error: null
};

export const fetchAppSettings = createAsyncThunk('finance/fetchAppSettings', async (_, { signal }) => {
  try {
    const res = await apiClient.get(`/settings`, { signal });
    return res.data?.data?.default_currency || 'USD';
  } catch {
    return 'USD';
  }
});

// Categories Async Thunks
export const fetchCategories = createAsyncThunk('finance/fetchCategories', async (_, { signal, rejectWithValue }) => {
  try {
    const res = await apiClient.get<ApiResponse<Category[]>>(`/categories`, { signal });
    return res.data.data;
  } catch (err: unknown) {
    const errorMsg = (err as { response?: { data?: { message?: string } } }).response?.data?.message || 'Failed to fetch categories';
    return rejectWithValue(errorMsg);
  }
});

export const createCategory = createAsyncThunk('finance/createCategory', async (data: Partial<Category>, { rejectWithValue }) => {
  try {
    const res = await apiClient.post<ApiResponse<Category>>(`/categories`, data);
    return res.data.data;
  } catch (err: unknown) {
    const errorMsg = (err as { response?: { data?: { message?: string } } }).response?.data?.message || 'Failed to create category';
    return rejectWithValue(errorMsg);
  }
});

// Transactions Async Thunks
export const fetchTransactions = createAsyncThunk('finance/fetchTransactions', async (filter: TransactionFilter | void, { signal, rejectWithValue }) => {
  try {
    const res = await apiClient.get<ApiResponse<Transaction[]>>(`/transactions`, { params: filter || {}, signal });
    return res.data.data;
  } catch (err: unknown) {
    const errorMsg = (err as { response?: { data?: { message?: string } } }).response?.data?.message || 'Failed to fetch transactions';
    return rejectWithValue(errorMsg);
  }
});

export const createTransaction = createAsyncThunk('finance/createTransaction', async (data: Partial<Transaction>, { rejectWithValue }) => {
  try {
    const res = await apiClient.post<ApiResponse<Transaction>>(`/transactions`, data);
    return res.data.data;
  } catch (err: unknown) {
    const errorMsg = (err as { response?: { data?: { message?: string } } }).response?.data?.message || 'Failed to create transaction';
    return rejectWithValue(errorMsg);
  }
});

export const updateTransaction = createAsyncThunk('finance/updateTransaction', async ({ id, data }: { id: number; data: Partial<Transaction> }, { rejectWithValue }) => {
  try {
    const res = await apiClient.put<ApiResponse<Transaction>>(`/transactions/${id}`, data);
    return res.data.data;
  } catch (err: unknown) {
    const errorMsg = (err as { response?: { data?: { message?: string } } }).response?.data?.message || 'Failed to update transaction';
    return rejectWithValue(errorMsg);
  }
});

export const deleteTransaction = createAsyncThunk('finance/deleteTransaction', async (id: number, { rejectWithValue }) => {
  try {
    await apiClient.delete<ApiResponse<{ id: number }>>(`/transactions/${id}`);
    return id;
  } catch (err: unknown) {
    const errorMsg = (err as { response?: { data?: { message?: string } } }).response?.data?.message || 'Failed to delete transaction';
    return rejectWithValue(errorMsg);
  }
});

// Budgets Async Thunks
export const fetchBudgets = createAsyncThunk('finance/fetchBudgets', async (_, { signal, rejectWithValue }) => {
  try {
    const res = await apiClient.get<ApiResponse<Budget[]>>(`/budgets`, { signal });
    return res.data.data;
  } catch (err: unknown) {
    const errorMsg = (err as { response?: { data?: { message?: string } } }).response?.data?.message || 'Failed to fetch budgets';
    return rejectWithValue(errorMsg);
  }
});

export const createBudget = createAsyncThunk('finance/createBudget', async (data: Partial<Budget>, { rejectWithValue }) => {
  try {
    const res = await apiClient.post<ApiResponse<Budget>>(`/budgets`, data);
    return res.data.data;
  } catch (err: unknown) {
    const errorMsg = (err as { response?: { data?: { message?: string } } }).response?.data?.message || 'Failed to create budget';
    return rejectWithValue(errorMsg);
  }
});

export const updateBudget = createAsyncThunk('finance/updateBudget', async ({ id, data }: { id: number; data: Partial<Budget> }, { rejectWithValue }) => {
  try {
    const res = await apiClient.put<ApiResponse<Budget>>(`/budgets/${id}`, data);
    return res.data.data;
  } catch (err: unknown) {
    const errorMsg = (err as { response?: { data?: { message?: string } } }).response?.data?.message || 'Failed to update budget';
    return rejectWithValue(errorMsg);
  }
});

export const deleteBudget = createAsyncThunk('finance/deleteBudget', async (id: number, { rejectWithValue }) => {
  try {
    await apiClient.delete<ApiResponse<{ id: number }>>(`/budgets/${id}`);
    return id;
  } catch (err: unknown) {
    const errorMsg = (err as { response?: { data?: { message?: string } } }).response?.data?.message || 'Failed to delete budget';
    return rejectWithValue(errorMsg);
  }
});

// Goals Async Thunks
export const fetchGoals = createAsyncThunk('finance/fetchGoals', async (_, { signal, rejectWithValue }) => {
  try {
    const res = await apiClient.get<ApiResponse<Goal[]>>(`/goals`, { signal });
    return res.data.data;
  } catch (err: unknown) {
    const errorMsg = (err as { response?: { data?: { message?: string } } }).response?.data?.message || 'Failed to fetch goals';
    return rejectWithValue(errorMsg);
  }
});

export const createGoal = createAsyncThunk('finance/createGoal', async (data: Partial<Goal>, { rejectWithValue }) => {
  try {
    const res = await apiClient.post<ApiResponse<Goal>>(`/goals`, data);
    return res.data.data;
  } catch (err: unknown) {
    const errorMsg = (err as { response?: { data?: { message?: string } } }).response?.data?.message || 'Failed to create goal';
    return rejectWithValue(errorMsg);
  }
});

export const updateGoal = createAsyncThunk('finance/updateGoal', async ({ id, data }: { id: number; data: Partial<Goal> }, { rejectWithValue }) => {
  try {
    const res = await apiClient.put<ApiResponse<Goal>>(`/goals/${id}`, data);
    return res.data.data;
  } catch (err: unknown) {
    const errorMsg = (err as { response?: { data?: { message?: string } } }).response?.data?.message || 'Failed to update goal';
    return rejectWithValue(errorMsg);
  }
});

export const deleteGoal = createAsyncThunk('finance/deleteGoal', async (id: number, { rejectWithValue }) => {
  try {
    await apiClient.delete<ApiResponse<{ id: number }>>(`/goals/${id}`);
    return id;
  } catch (err: unknown) {
    const errorMsg = (err as { response?: { data?: { message?: string } } }).response?.data?.message || 'Failed to delete goal';
    return rejectWithValue(errorMsg);
  }
});

// Recurring Transactions Async Thunks
export const fetchRecurringTransactions = createAsyncThunk('finance/fetchRecurringTransactions', async (_, { signal, rejectWithValue }) => {
  try {
    const res = await apiClient.get<ApiResponse<RecurringTransaction[]>>(`/recurring-transactions`, { signal });
    return res.data.data;
  } catch (err: unknown) {
    const errorMsg = (err as { response?: { data?: { message?: string } } }).response?.data?.message || 'Failed to fetch recurring transactions';
    return rejectWithValue(errorMsg);
  }
});

export const createRecurringTransaction = createAsyncThunk('finance/createRecurringTransaction', async (data: Partial<RecurringTransaction>, { rejectWithValue }) => {
  try {
    const res = await apiClient.post<ApiResponse<RecurringTransaction>>(`/recurring-transactions`, data);
    return res.data.data;
  } catch (err: unknown) {
    const errorMsg = (err as { response?: { data?: { message?: string } } }).response?.data?.message || 'Failed to create recurring transaction';
    return rejectWithValue(errorMsg);
  }
});

export const updateRecurringTransaction = createAsyncThunk('finance/updateRecurringTransaction', async ({ id, data }: { id: number; data: Partial<RecurringTransaction> }, { rejectWithValue }) => {
  try {
    const res = await apiClient.put<ApiResponse<RecurringTransaction>>(`/recurring-transactions/${id}`, data);
    return res.data.data;
  } catch (err: unknown) {
    const errorMsg = (err as { response?: { data?: { message?: string } } }).response?.data?.message || 'Failed to update recurring transaction';
    return rejectWithValue(errorMsg);
  }
});

export const deleteRecurringTransaction = createAsyncThunk('finance/deleteRecurringTransaction', async (id: number, { rejectWithValue }) => {
  try {
    await apiClient.delete<ApiResponse<{ id: number }>>(`/recurring-transactions/${id}`);
    return id;
  } catch (err: unknown) {
    const errorMsg = (err as { response?: { data?: { message?: string } } }).response?.data?.message || 'Failed to delete recurring transaction';
    return rejectWithValue(errorMsg);
  }
});

/**
 * Convenience alias used by the recurring manager / wrapper: fetch the list of
 * recurring rules (mirrors `fetchTransactions`).
 */
export const fetchRecurring = fetchRecurringTransactions;

/**
 * Generate transactions for every due recurring rule, then refresh both the
 * transactions and recurring lists so the UI reflects the new state.
 */
export const generateDueRecurring = createAsyncThunk('finance/generateDueRecurring', async (_, { dispatch, rejectWithValue }) => {
  try {
    const res = await apiClient.post<ApiResponse<{ createdCount: number }>>(`/recurring-transactions/generate`);
    await dispatch(fetchTransactions());
    await dispatch(fetchRecurringTransactions());
    return res.data.data;
  } catch (err: unknown) {
    const errorMsg = (err as { response?: { data?: { message?: string } } }).response?.data?.message || 'Failed to generate due transactions';
    return rejectWithValue(errorMsg);
  }
});

const financeSlice = createSlice({
  name: 'finance',
  initialState,
  reducers: {},
  extraReducers: (builder) => {
    builder
      // Categories
      .addCase(fetchCategories.pending, (state) => {
        state.loading = true;
      })
      .addCase(fetchCategories.fulfilled, (state, action: PayloadAction<Category[]>) => {
        state.loading = false;
        state.categories = action.payload;
      })
      .addCase(fetchCategories.rejected, (state, action) => {
        state.loading = false;
        state.error = action.payload as string;
      })
      .addCase(createCategory.fulfilled, (state, action: PayloadAction<Category>) => {
        state.categories.push(action.payload);
      })
      // Transactions
      .addCase(fetchTransactions.pending, (state) => {
        state.loading = true;
      })
      .addCase(fetchTransactions.fulfilled, (state, action: PayloadAction<Transaction[]>) => {
        state.loading = false;
        state.transactions = action.payload;
      })
      .addCase(fetchTransactions.rejected, (state, action) => {
        state.loading = false;
        state.error = action.payload as string;
      })
      .addCase(createTransaction.fulfilled, (state, action: PayloadAction<Transaction>) => {
        state.transactions.unshift(action.payload);
      })
      .addCase(updateTransaction.fulfilled, (state, action: PayloadAction<Transaction>) => {
        const index = state.transactions.findIndex(t => t.id === action.payload.id);
        if (index !== -1) state.transactions[index] = action.payload;
      })
      .addCase(deleteTransaction.fulfilled, (state, action: PayloadAction<number>) => {
        state.transactions = state.transactions.filter(t => t.id !== action.payload);
      })
      // Budgets
      .addCase(fetchBudgets.pending, (state) => {
        state.loading = true;
      })
      .addCase(fetchBudgets.fulfilled, (state, action: PayloadAction<Budget[]>) => {
        state.loading = false;
        state.budgets = action.payload;
      })
      .addCase(fetchBudgets.rejected, (state, action) => {
        state.loading = false;
        state.error = action.payload as string;
      })
      .addCase(createBudget.fulfilled, (state, action: PayloadAction<Budget>) => {
        state.budgets.push(action.payload);
      })
      .addCase(updateBudget.fulfilled, (state, action: PayloadAction<Budget>) => {
        const index = state.budgets.findIndex(b => b.id === action.payload.id);
        if (index !== -1) state.budgets[index] = action.payload;
      })
      .addCase(deleteBudget.fulfilled, (state, action: PayloadAction<number>) => {
        state.budgets = state.budgets.filter(b => b.id !== action.payload);
      })
      // Goals
      .addCase(fetchGoals.pending, (state) => {
        state.loading = true;
      })
      .addCase(fetchGoals.fulfilled, (state, action: PayloadAction<Goal[]>) => {
        state.loading = false;
        state.goals = action.payload;
      })
      .addCase(fetchGoals.rejected, (state, action) => {
        state.loading = false;
        state.error = action.payload as string;
      })
      .addCase(createGoal.fulfilled, (state, action: PayloadAction<Goal>) => {
        state.goals.push(action.payload);
      })
      .addCase(updateGoal.fulfilled, (state, action: PayloadAction<Goal>) => {
        const index = state.goals.findIndex(g => g.id === action.payload.id);
        if (index !== -1) state.goals[index] = action.payload;
      })
      .addCase(deleteGoal.fulfilled, (state, action: PayloadAction<number>) => {
        state.goals = state.goals.filter(g => g.id !== action.payload);
      })
      // Recurring Transactions
      .addCase(fetchRecurringTransactions.pending, (state) => {
        state.loading = true;
      })
      .addCase(fetchRecurringTransactions.fulfilled, (state, action: PayloadAction<RecurringTransaction[]>) => {
        state.loading = false;
        state.recurringTransactions = action.payload;
      })
      .addCase(fetchRecurringTransactions.rejected, (state, action) => {
        state.loading = false;
        state.error = action.payload as string;
      })
      .addCase(createRecurringTransaction.fulfilled, (state, action: PayloadAction<RecurringTransaction>) => {
        state.recurringTransactions.unshift(action.payload);
      })
      .addCase(updateRecurringTransaction.fulfilled, (state, action: PayloadAction<RecurringTransaction>) => {
        const index = state.recurringTransactions.findIndex(r => r.id === action.payload.id);
        if (index !== -1) state.recurringTransactions[index] = action.payload;
      })
      .addCase(deleteRecurringTransaction.fulfilled, (state, action: PayloadAction<number>) => {
        state.recurringTransactions = state.recurringTransactions.filter(r => r.id !== action.payload);
      })
      .addCase(generateDueRecurring.pending, (state) => {
        state.loading = true;
      })
      .addCase(generateDueRecurring.fulfilled, (state) => {
        state.loading = false;
      })
      .addCase(generateDueRecurring.rejected, (state, action) => {
        state.loading = false;
        state.error = action.payload as string;
      })
      .addCase(fetchAppSettings.fulfilled, (state, action: PayloadAction<string>) => {
        state.defaultCurrency = action.payload;
      });
  }
});

export default financeSlice.reducer;

import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import { DataTable } from './components/data-table'
import { DataTableToolbar } from './components/data-table-toolbar'

// Mock the complex hooks used by DataTable
vi.mock('./hooks/use-data-table', () => ({
  useDataTable: vi.fn(),
}))
vi.mock('next/navigation', () => ({
  useRouter: vi.fn(() => ({ push: vi.fn(), replace: vi.fn() })),
  useSearchParams: vi.fn(() => new URLSearchParams()),
  usePathname: vi.fn(() => '/test'),
}))
vi.mock('@/components/ui/toast', () => ({
  useToastManager: vi.fn(() => ({ add: vi.fn() })),
}))
vi.mock('@base-ui/react/toast', () => ({
  useToastManager: vi.fn(() => ({ add: vi.fn() })),
}))

import { useDataTable } from './hooks/use-data-table'

const mockUsers = [
  { id: '1', name: 'Alice Johnson', status: 'active' },
  { id: '2', name: 'Bob Smith', status: 'active' },
  { id: '3', name: 'Charlie Brown', status: 'inactive' },
]

type User = (typeof mockUsers)[number]

const testColumns = [
  { accessorKey: 'name', id: 'name', header: 'Name' },
  { accessorKey: 'status', id: 'status', header: 'Status' },
] as any

const defaultTableApi = {
  allRows: mockUsers,
  totalRowCount: 3,
  isInitialLoading: false,
  isLoadingMore: false,
  error: null,
  hasMorePages: false,
  loadMore: vi.fn(),
  search: '',
  setSearch: vi.fn(),
  sorting: [],
  setSorting: vi.fn(),
  selectedIds: new Set<string>(),
  selectedCount: 0,
  someRowsSelected: false,
  allRowsSelected: false,
  toggleRowSelection: vi.fn(),
  toggleSelectAll: vi.fn(),
  isRowSelected: vi.fn(() => false),
  virtualizer: { getTotalSize: () => 0, getVirtualItems: () => [] },
  virtualRows: [
    { index: 0, start: 0, size: 1 },
    { index: 1, start: 1, size: 1 },
    { index: 2, start: 2, size: 1 },
  ],
  scrollRef: { current: null },
  deleteMutation: { mutate: vi.fn(), isSuccess: false, isError: false, isPending: false, data: undefined },
  isDeleting: false,
  refresh: vi.fn(),
  allColumnWidths: ['48px', '1fr', '1fr'],
  selectionColumnWidth: 50,
  query: { isFetching: false, refetch: vi.fn() },
}

const renderTable = (overrides: Partial<Parameters<typeof DataTable>[0]> = {}) => {
  ;(useDataTable as ReturnType<typeof vi.fn>).mockReturnValue(defaultTableApi)

  const onDelete = vi.fn(async () => ({ deletedIds: [], failed: [] }))
  const renderBulkActions = vi.fn(() => <div>bulk actions</div>)

  const utils = render(
    <DataTable<User>
      id="test-table"
      columns={testColumns}
      fetchPage={vi.fn(async () => ({ data: mockUsers, nextCursor: null, hasMore: false })) as any}
      getRowId={(row) => row.id}
      queryKey={['users']}
      enableRowSelection
      renderBulkActions={renderBulkActions}
      onDelete={onDelete}
      {...overrides}
    />,
  )

  return { ...utils, onDelete, renderBulkActions }
}

describe('DataTable', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    Object.assign(defaultTableApi, {
      allRows: mockUsers,
      totalRowCount: 3,
      isInitialLoading: false,
      isLoadingMore: false,
      error: null,
      hasMorePages: false,
      selectedIds: new Set<string>(),
      selectedCount: 0,
      someRowsSelected: false,
      allRowsSelected: false,
      virtualRows: [
        { index: 0, start: 0, size: 1 },
        { index: 1, start: 1, size: 1 },
        { index: 2, start: 2, size: 1 },
      ],
    })
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('renders skeleton rows on initial load', () => {
    Object.assign(defaultTableApi, { isInitialLoading: true, allRows: [], virtualRows: [] })
    const { container } = renderTable()

    expect(screen.queryByText('Loading records…')).not.toBeInTheDocument()
    expect(container.querySelectorAll('.animate-pulse').length).toBeGreaterThan(0)
  })

  it('shows column headers during initial load', () => {
    Object.assign(defaultTableApi, { isInitialLoading: true, allRows: [], virtualRows: [] })
    renderTable()

    expect(screen.getByText('Name')).toBeInTheDocument()
    expect(screen.getByText('Status')).toBeInTheDocument()
  })

  it('renders empty state when no data', () => {
    Object.assign(defaultTableApi, { allRows: [], isInitialLoading: false })
    renderTable()

    expect(screen.getByText('No records found.')).toBeInTheDocument()
  })

  it('renders error state', () => {
    Object.assign(defaultTableApi, {
      allRows: [],
      isInitialLoading: false,
      error: new Error('Failed to load'),
    })
    renderTable()

    expect(screen.getByText('Failed to load records.')).toBeInTheDocument()
  })

  it('renders data rows', () => {
    renderTable()

    expect(screen.getAllByText('Alice Johnson').length).toBeGreaterThan(0)
    expect(screen.getByText('Bob Smith')).toBeInTheDocument()
    expect(screen.getByText('Charlie Brown')).toBeInTheDocument()
  })

  it('calls setSearch when search input changes', () => {
    vi.useFakeTimers()
    renderTable()

    const searchInput = screen.getByPlaceholderText('Search…')
    fireEvent.input(searchInput, { target: { value: 'Alice' } })
    vi.advanceTimersByTime(300)

    expect(defaultTableApi.setSearch).toHaveBeenCalledWith('Alice')
    vi.useRealTimers()
  })

  it('calls setSorting when column header is clicked', () => {
    renderTable()

    const nameHeader = screen.getByText('Name').closest('[role="columnheader"]')
    expect(nameHeader).toBeInTheDocument()
    fireEvent.click(nameHeader!)
    expect(defaultTableApi.setSorting).toHaveBeenCalled()
  })

  it('toggles row selection via checkbox input', () => {
    Object.assign(defaultTableApi, { selectedCount: 0 })
    renderTable()

    const checkboxes = screen.getAllByRole('checkbox')
    expect(checkboxes.length).toBeGreaterThan(1)

    const rowCheckbox = checkboxes[1]
    fireEvent.click(rowCheckbox)

    expect(defaultTableApi.toggleRowSelection).toHaveBeenCalledWith('1', true)
  })

  it('shows bulk action sheet when rows selected', () => {
    Object.assign(defaultTableApi, { selectedCount: 1, someRowsSelected: true })
    renderTable()

    expect(screen.getByRole('button', { name: /clear selection/i })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /delete selected/i })).toBeInTheDocument()
  })

  it('shows load more button when more pages exist', () => {
    Object.assign(defaultTableApi, { hasMorePages: true, isLoadingMore: false })
    renderTable()

    expect(screen.getByText('Load more')).toBeInTheDocument()
  })

  it('calls loadMore when load more button is clicked', () => {
    Object.assign(defaultTableApi, { hasMorePages: true, isLoadingMore: false })
    renderTable()

    const button = screen.getByText('Load more')
    fireEvent.click(button)
    expect(defaultTableApi.loadMore).toHaveBeenCalled()
  })

  it('shows loading state while loading more', () => {
    Object.assign(defaultTableApi, { hasMorePages: true, isLoadingMore: true })
    renderTable()

    expect(screen.getByRole('button', { name: /fetching/i })).toBeInTheDocument()
  })

  it('keeps existing rows visible while loading more', () => {
    Object.assign(defaultTableApi, { hasMorePages: true, isLoadingMore: true })
    renderTable()

    expect(screen.getByText('Alice Johnson')).toBeInTheDocument()
    expect(screen.getByText('Bob Smith')).toBeInTheDocument()
    expect(screen.getByText('Charlie Brown')).toBeInTheDocument()
  })

  it('renders skeleton rows below existing data when loading more', () => {
    Object.assign(defaultTableApi, { hasMorePages: true, isLoadingMore: true })
    const { container } = renderTable()

    const skeletonRows = container.querySelectorAll('.animate-pulse')
    expect(skeletonRows.length).toBeGreaterThan(0)
  })

  it('does not render Add link when addUrl is not provided', () => {
    renderTable()

    expect(screen.queryByText(/^Add$/)).not.toBeInTheDocument()
    expect(screen.queryByRole('link')).not.toBeInTheDocument()
  })

  it('renders Add link when addUrl is provided', () => {
    renderTable({ addUrl: '/students/add' })

    const addLink = screen.getByRole('link', { name: /^Add$/ })
    expect(addLink).toBeInTheDocument()
    expect(addLink).toHaveAttribute('href', '/students/add')
  })
})

describe('DataTableToolbar', () => {
  const renderToolbar = (overrides: Partial<Parameters<typeof DataTableToolbar>[0]> = {}) => {
    const defaultProps = {
      id: 'test-toolbar',
      search: '',
      setSearch: vi.fn(),
    }
    return render(<DataTableToolbar {...defaultProps} {...overrides} />)
  }

  it('renders search input', () => {
    renderToolbar()

    expect(screen.getByPlaceholderText('Search…')).toBeInTheDocument()
  })

  it('renders Add link when addUrl is provided', () => {
    renderToolbar({ addUrl: '/students/add' })

    const addLink = screen.getByRole('link', { name: /^Add$/ })
    expect(addLink).toBeInTheDocument()
    expect(addLink).toHaveAttribute('href', '/students/add')
  })

  it('does not render Add link when addUrl is not provided', () => {
    renderToolbar()

    expect(screen.queryByRole('link', { name: /^Add$/ })).not.toBeInTheDocument()
  })

  it('debounces search changes', () => {
    vi.useFakeTimers()
    const setSearch = vi.fn()
    renderToolbar({ setSearch })

    const searchInput = screen.getByPlaceholderText('Search…')
    fireEvent.input(searchInput, { target: { value: 'Alice' } })

    // Should not call setSearch immediately
    expect(setSearch).not.toHaveBeenCalled()

    vi.advanceTimersByTime(300)
    expect(setSearch).toHaveBeenCalledWith('Alice')

    vi.useRealTimers()
  })
})

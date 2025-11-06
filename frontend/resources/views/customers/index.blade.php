@extends('layouts.app')

@section('title', 'Customer List')

@section('content')
<div class="d-flex justify-content-between align-items-center mb-4">
    <h2>Customer List</h2>
    <a href="{{ route('customers.create') }}" class="btn btn-primary">
        <i class="bi bi-plus-circle"></i> Add New Customer
    </a>
</div>

<div class="card">
    <div class="card-body">
        <div class="table-responsive">
            <table class="table table-striped table-hover">
                <thead>
                    <tr>
                        <th>ID</th>
                        <th>Name</th>
                        <th>Date of Birth</th>
                        <th>Phone</th>
                        <th>Email</th>
                        <th>Family Members</th>
                        <th>Actions</th>
                    </tr>
                </thead>
                <tbody>
                    @forelse($customers ?? [] as $customer)
                        <tr>
                            <td>{{ $customer['cst_id'] ?? 'N/A' }}</td>
                            <td>{{ $customer['cst_name'] ?? 'N/A' }}</td>
                            <td>{{ $customer['cst_dob'] ?? 'N/A' }}</td>
                            <td>{{ $customer['cst_phonenum'] ?? 'N/A' }}</td>
                            <td>{{ $customer['cst_email'] ?? 'N/A' }}</td>
                            <td>
                                @if(isset($customer['family_list']) && is_array($customer['family_list']) && count($customer['family_list']) > 0)
                                    <span class="badge bg-info">{{ count($customer['family_list']) }} members</span>
                                @else
                                    <span class="badge bg-secondary">No family</span>
                                @endif
                            </td>
                            <td>
                                <a href="{{ route('customers.edit', $customer['cst_id'] ?? 0) }}" class="btn btn-sm btn-warning">
                                    <i class="bi bi-pencil"></i> Edit
                                </a>
                                <form action="{{ route('customers.destroy', $customer['cst_id'] ?? 0) }}" method="POST" class="d-inline" onsubmit="return confirm('Are you sure you want to delete this customer?');">
                                    @csrf
                                    @method('DELETE')
                                    <button type="submit" class="btn btn-sm btn-danger">
                                        <i class="bi bi-trash"></i> Delete
                                    </button>
                                </form>
                            </td>
                        </tr>
                    @empty
                        <tr>
                            <td colspan="7" class="text-center py-4">
                                <div class="text-muted">
                                    <i class="bi bi-inbox" style="font-size: 3rem;"></i>
                                    <p class="mt-2">No customers found. <a href="{{ route('customers.create') }}">Add your first customer</a></p>
                                </div>
                            </td>
                        </tr>
                    @endforelse
                </tbody>
            </table>
        </div>
    </div>
</div>
@endsection
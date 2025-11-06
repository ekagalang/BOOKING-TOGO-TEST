@extends('layouts.app')

@section('title', 'Edit Customer')

@section('content')
<div class="row justify-content-center">
    <div class="col-md-10">
        <div class="card">
            <div class="card-header">
                <h4 class="mb-0">Edit Customer</h4>
            </div>
            <div class="card-body">
                <form action="{{ route('customers.update', $customer['cst_id'] ?? 0) }}" method="POST" id="customerForm">
                    @csrf
                    @method('PUT')
                    
                    <h5 class="mb-3">USER</h5>
                    
                    <div class="mb-3">
                        <label for="cst_name" class="form-label">Nama</label>
                        <input type="text" class="form-control @error('cst_name') is-invalid @enderror" id="cst_name" name="cst_name" value="{{ old('cst_name', $customer['cst_name'] ?? '') }}" placeholder="Masukkan nama anda" required>
                        @error('cst_name')
                            <div class="invalid-feedback">{{ $message }}</div>
                        @enderror
                    </div>

                    <div class="mb-3">
                        <label for="cst_dob" class="form-label">Tanggal Lahir</label>
                        <input type="date" class="form-control @error('cst_dob') is-invalid @enderror" id="cst_dob" name="cst_dob" value="{{ old('cst_dob', $customer['cst_dob'] ?? '') }}" placeholder="Pilih tanggal" required>
                        @error('cst_dob')
                            <div class="invalid-feedback">{{ $message }}</div>
                        @enderror
                    </div>

                    <div class="mb-3">
                        <label for="nationality_id" class="form-label">Kewarganegaraan</label>
                        <select class="form-select @error('nationality_id') is-invalid @enderror" id="nationality_id" name="nationality_id" required>
                            <option value="">Pilih kewarganegaraan</option>
                            @foreach($nationalities ?? [] as $nationality)
                                <option value="{{ $nationality['nationality_id'] }}" {{ old('nationality_id', $customer['nationality_id'] ?? '') == $nationality['nationality_id'] ? 'selected' : '' }}>
                                    {{ $nationality['nationality_name'] }}
                                </option>
                            @endforeach
                        </select>
                        @error('nationality_id')
                            <div class="invalid-feedback">{{ $message }}</div>
                        @enderror
                    </div>

                    <div class="mb-3">
                        <label for="cst_phonenum" class="form-label">Nomor Telepon</label>
                        <input type="text" class="form-control @error('cst_phonenum') is-invalid @enderror" id="cst_phonenum" name="cst_phonenum" value="{{ old('cst_phonenum', $customer['cst_phonenum'] ?? '') }}" placeholder="08xxxxxxxxxx" required>
                        @error('cst_phonenum')
                            <div class="invalid-feedback">{{ $message }}</div>
                        @enderror
                    </div>

                    <div class="mb-3">
                        <label for="cst_email" class="form-label">Email</label>
                        <input type="email" class="form-control @error('cst_email') is-invalid @enderror" id="cst_email" name="cst_email" value="{{ old('cst_email', $customer['cst_email'] ?? '') }}" placeholder="email@example.com" required>
                        @error('cst_email')
                            <div class="invalid-feedback">{{ $message }}</div>
                        @enderror
                    </div>

                    <hr class="my-4">

                    <div class="d-flex justify-content-between align-items-center mb-3">
                        <h5 class="mb-0">Keluarga</h5>
                        <button type="button" class="btn btn-sm btn-primary" id="addFamily">
                            + Tambah Keluarga
                        </button>
                    </div>

                    <div id="familyContainer">
                        @if(isset($customer['family_list']) && is_array($customer['family_list']) && count($customer['family_list']) > 0)
                            @foreach($customer['family_list'] as $index => $family)
                                <div class="family-form border p-3 mb-3 rounded">
                                    <div class="row">
                                        <div class="col-md-4 mb-3">
                                            <label class="form-label">Nama</label>
                                            <input type="text" class="form-control" name="family_name[]" value="{{ $family['fl_name'] ?? '' }}" placeholder="Masukkan Nama">
                                        </div>
                                        <div class="col-md-3 mb-3">
                                            <label class="form-label">Tanggal Lahir</label>
                                            <input type="date" class="form-control" name="family_dob[]" value="{{ $family['fl_dob'] ?? '' }}" placeholder="Pilih tanggal">
                                        </div>
                                        <div class="col-md-3 mb-3">
                                            <label class="form-label">Hubungan</label>
                                            <input type="text" class="form-control" name="family_relation[]" value="{{ $family['fl_relation'] ?? '' }}" placeholder="e.g., Suami, Istri, Anak">
                                        </div>
                                        <div class="col-md-2 mb-3">
                                            <label class="form-label">&nbsp;</label>
                                            <button type="button" class="btn btn-danger w-100 remove-family">Hapus</button>
                                        </div>
                                    </div>
                                </div>
                            @endforeach
                        @endif
                    </div>

                    <div class="mt-4">
                        <button type="submit" class="btn btn-success">
                            <i class="bi bi-check-circle"></i> Update
                        </button>
                        <a href="{{ route('customers.index') }}" class="btn btn-secondary">
                            <i class="bi bi-x-circle"></i> Cancel
                        </a>
                    </div>
                </form>
            </div>
        </div>
    </div>
</div>
@endsection

@push('scripts')
<script>
    let familyIndex = {{ isset($customer['family_list']) && is_array($customer['family_list']) ? count($customer['family_list']) : 0 }};

    document.getElementById('addFamily').addEventListener('click', function() {
        addFamilyForm();
    });

    function addFamilyForm() {
        const container = document.getElementById('familyContainer');
        const familyForm = document.createElement('div');
        familyForm.className = 'family-form border p-3 mb-3 rounded';
        familyForm.innerHTML = `
            <div class="row">
                <div class="col-md-4 mb-3">
                    <label class="form-label">Nama</label>
                    <input type="text" class="form-control" name="family_name[]" placeholder="Masukkan Nama">
                </div>
                <div class="col-md-3 mb-3">
                    <label class="form-label">Tanggal Lahir</label>
                    <input type="date" class="form-control" name="family_dob[]" placeholder="Pilih tanggal">
                </div>
                <div class="col-md-3 mb-3">
                    <label class="form-label">Hubungan</label>
                    <input type="text" class="form-control" name="family_relation[]" placeholder="e.g., Suami, Istri, Anak">
                </div>
                <div class="col-md-2 mb-3">
                    <label class="form-label">&nbsp;</label>
                    <button type="button" class="btn btn-danger w-100 remove-family">Hapus</button>
                </div>
            </div>
        `;
        container.appendChild(familyForm);
        familyIndex++;
    }

    // Add event delegation for dynamically created remove buttons
    document.getElementById('familyContainer').addEventListener('click', function(e) {
        if (e.target.classList.contains('remove-family')) {
            e.target.closest('.family-form').remove();
        }
    });
</script>
@endpush
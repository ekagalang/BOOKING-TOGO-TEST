<?php

namespace App\Http\Controllers;

use Illuminate\Http\Request;
use Illuminate\Support\Facades\Http;

class CustomerController extends Controller
{
    private $apiBaseUrl;

    public function __construct()
    {
        $this->apiBaseUrl = config('services.api.base_url');
    }

    public function index()
    {
        try {
            $response = Http::get($this->apiBaseUrl . '/customers');
            $customers = $response->successful() && isset($response->json()['data']) 
                ? $response->json()['data'] 
                : [];
        } catch (\Exception $e) {
            $customers = [];
        }
        
        return view('customers.index', compact('customers'));
    }

    public function create()
    {
        try {
            $response = Http::get($this->apiBaseUrl . '/nationalities');
            $nationalities = $response->successful() && isset($response->json()['data']) 
                ? $response->json()['data'] 
                : [];
        } catch (\Exception $e) {
            $nationalities = [];
        }
        
        return view('customers.create', compact('nationalities'));
    }

    public function store(Request $request)
    {
        $request->validate([
            'cst_name' => 'required|string|max:50',
            'cst_dob' => 'required|date',
            'nationality_id' => 'required|integer',
            'cst_phonenum' => 'required|string|max:20',
            'cst_email' => 'required|email|max:50',
        ]);

        $familyList = [];
        if ($request->has('family_name') && is_array($request->family_name)) {
            foreach ($request->family_name as $index => $name) {
                if (!empty($name)) {
                    $familyList[] = [
                        'fl_name' => $name,
                        'fl_dob' => $request->family_dob[$index] ?? '',
                        'fl_relation' => $request->family_relation[$index] ?? '',
                    ];
                }
            }
        }

        $data = [
            'cst_name' => $request->cst_name,
            'cst_dob' => $request->cst_dob,
            'nationality_id' => (int)$request->nationality_id,
            'cst_phonenum' => $request->cst_phonenum,
            'cst_email' => $request->cst_email,
            'family_list' => $familyList,
        ];

        try {
            $response = Http::post($this->apiBaseUrl . '/customers', $data);

            if ($response->successful()) {
                return redirect()->route('customers.index')->with('success', 'Customer created successfully');
            }

            return back()->withErrors(['error' => 'Failed to create customer: ' . ($response->json()['message'] ?? 'Unknown error')])->withInput();
        } catch (\Exception $e) {
            return back()->withErrors(['error' => 'Connection error: ' . $e->getMessage()])->withInput();
        }
    }

    public function edit($id)
    {
        try {
            $customerResponse = Http::get($this->apiBaseUrl . '/customers/' . $id);
            $nationalitiesResponse = Http::get($this->apiBaseUrl . '/nationalities');
            
            if (!$customerResponse->successful()) {
                return redirect()->route('customers.index')->withErrors(['error' => 'Customer not found']);
            }

            $customer = $customerResponse->json()['data'] ?? null;
            $nationalities = $nationalitiesResponse->successful() && isset($nationalitiesResponse->json()['data']) 
                ? $nationalitiesResponse->json()['data'] 
                : [];

            // Pastikan family_list ada
            if (!isset($customer['family_list'])) {
                $customer['family_list'] = [];
            }
            
            return view('customers.edit', compact('customer', 'nationalities'));
        } catch (\Exception $e) {
            return redirect()->route('customers.index')->withErrors(['error' => 'Connection error: ' . $e->getMessage()]);
        }
    }

    public function update(Request $request, $id)
    {
        $request->validate([
            'cst_name' => 'required|string|max:50',
            'cst_dob' => 'required|date',
            'nationality_id' => 'required|integer',
            'cst_phonenum' => 'required|string|max:20',
            'cst_email' => 'required|email|max:50',
        ]);

        $familyList = [];
        if ($request->has('family_name') && is_array($request->family_name)) {
            foreach ($request->family_name as $index => $name) {
                if (!empty($name)) {
                    $familyList[] = [
                        'fl_name' => $name,
                        'fl_dob' => $request->family_dob[$index] ?? '',
                        'fl_relation' => $request->family_relation[$index] ?? '',
                    ];
                }
            }
        }

        $data = [
            'cst_name' => $request->cst_name,
            'cst_dob' => $request->cst_dob,
            'nationality_id' => (int)$request->nationality_id,
            'cst_phonenum' => $request->cst_phonenum,
            'cst_email' => $request->cst_email,
            'family_list' => $familyList,
        ];

        try {
            $response = Http::put($this->apiBaseUrl . '/customers/' . $id, $data);

            if ($response->successful()) {
                return redirect()->route('customers.index')->with('success', 'Customer updated successfully');
            }

            return back()->withErrors(['error' => 'Failed to update customer: ' . ($response->json()['message'] ?? 'Unknown error')])->withInput();
        } catch (\Exception $e) {
            return back()->withErrors(['error' => 'Connection error: ' . $e->getMessage()])->withInput();
        }
    }

    public function destroy($id)
    {
        try {
            $response = Http::delete($this->apiBaseUrl . '/customers/' . $id);

            if ($response->successful()) {
                return redirect()->route('customers.index')->with('success', 'Customer deleted successfully');
            }

            return back()->withErrors(['error' => 'Failed to delete customer']);
        } catch (\Exception $e) {
            return back()->withErrors(['error' => 'Connection error: ' . $e->getMessage()]);
        }
    }
}
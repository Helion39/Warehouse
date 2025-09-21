// Simple mock server for development
import express from 'express';
import cors from 'cors';
const app = express();
const PORT = 8080;

// Middleware
app.use(cors());
app.use(express.json());

// Mock login endpoint
app.post('/api/v1/auth/login', (req, res) => {
    console.log('🔍 Login request received:', req.body);
    const { username, password, email } = req.body;

    // Check both username and email fields, accept both email formats
    const loginEmail = username || email;
    console.log('📧 Login email:', loginEmail, 'Password:', password);

    // Debug: Show what we're comparing
    console.log('🔍 Comparing:', {
        received_email: loginEmail,
        received_password: password,
        expected_emails: ['manager@mail.com', 'manager@gmail.com'],
        expected_password: 'manager123',
        email_match: (loginEmail === 'manager@mail.com' || loginEmail === 'manager@gmail.com'),
        password_match: password === 'manager123'
    });

    // More permissive check for debugging - accept any manager email with manager123
    if (loginEmail && loginEmail.includes('manager') && password === 'manager123') {
        res.json({
            success: true,
            data: {
                token: 'mock-jwt-token-12345',
                user: {
                    id: '1',
                    username: 'manager@mail.com',
                    email: 'manager@mail.com',
                    name: 'Manager User',
                    roles: 'Manager',
                    role: {
                        id: '1',
                        name: 'Manager',
                        permissions: []
                    }
                }
            },
            message: 'Login successful'
        });
    } else {
        res.status(401).json({
            success: false,
            message: 'Invalid credentials'
        });
    }
});

// Mock current user endpoint
app.get('/api/v1/auth/me', (req, res) => {
    res.json({
        success: true,
        data: {
            id: '1',
            username: 'manager@mail.com',
            email: 'manager@mail.com',
            name: 'Manager User',
            role: {
                id: '1',
                name: 'Manager',
                permissions: []
            }
        }
    });
});

// Mock transactions endpoint (with products)
app.get('/api/v1/transactions/with-products', (req, res) => {
    res.json({
        success: true,
        data: {
            transactions: [
                {
                    id: 1,
                    name: "John Doe",
                    phone: "086818212",
                    email: "john@example.com",
                    address: "123 Main Street",
                    sub_total: 200000,
                    tax_total: 22000,
                    grand_total: 222000,
                    merchant_id: 1,
                    payment_status: "completed",
                    payment_method: "qris",
                    transaction_code: "TXN001",
                    notes: "Sample transaction",
                    transaction_products: [
                        {
                            id: 1,
                            product_id: 3,
                            product_name: "Lipstik Premium",
                            product_photo: "https://via.placeholder.com/150",
                            product_about: "High quality lipstick for professional use",
                            quantity: 1,
                            price: 200000,
                            sub_total: 200000,
                            transaction_id: 1,
                            category: {
                                id: 1,
                                name: "Cosmetics",
                                photo: ""
                            }
                        }
                    ]
                }
            ],
            pagination: {
                current_page: 1,
                total_pages: 1,
                total_records: 1,
                limit: 10,
                has_next: false,
                has_prev: false
            }
        }
    });
});

// Mock transactions endpoint (basic)
app.get('/api/v1/transactions', (req, res) => {
    res.json({
        success: true,
        data: {
            transactions: [
                {
                    id: 1,
                    name: "John Doe",
                    phone: "086818212",
                    email: "john@example.com",
                    address: "123 Main Street",
                    sub_total: 200000,
                    tax_total: 22000,
                    grand_total: 222000,
                    merchant_id: 1,
                    payment_status: "completed",
                    payment_method: "qris",
                    transaction_code: "TXN001",
                    notes: "Sample transaction",
                    transaction_products: [
                        {
                            id: 1,
                            product_id: 3,
                            product_name: "Lipstik Premium",
                            product_photo: "https://via.placeholder.com/150",
                            product_about: "High quality lipstick for professional use",
                            quantity: 1,
                            price: 200000,
                            sub_total: 200000,
                            transaction_id: 1,
                            category: {
                                id: 1,
                                name: "Cosmetics",
                                photo: ""
                            }
                        }
                    ]
                }
            ],
            pagination: {
                current_page: 1,
                total_pages: 1,
                total_records: 1,
                limit: 10,
                has_next: false,
                has_prev: false
            }
        }
    });
});

// Mock warehouses endpoint
app.get('/api/v1/warehouses', (req, res) => {
    res.json({
        success: true,
        data: [
            {
                id: 1,
                name: "Main Warehouse",
                location: "Jakarta",
                capacity: 1000,
                manager_id: 1,
                manager: {
                    id: 1,
                    name: "Manager User",
                    email: "manager@mail.com"
                }
            }
        ]
    });
});

// Test endpoint to verify server is working
app.post('/api/v1/test', (req, res) => {
    console.log('🧪 Test request received:', req.body);
    res.json({
        status: 'OK',
        message: 'Test endpoint working',
        received: req.body
    });
});

// Health check
app.get('/health', (req, res) => {
    res.json({ status: 'OK', message: 'Mock server is running' });
});

app.listen(PORT, () => {
    console.log(`🚀 Mock server running on http://localhost:${PORT}`);
    console.log('📝 Available endpoints:');
    console.log('  POST /api/v1/auth/login');
    console.log('  GET  /api/v1/auth/me');
    console.log('  GET  /health');
});

const API_URL = "http://localhost:8080/api";

let products = [];

// Format money in Nigerian Naira
function formatMoney(amount) {
    return new Intl.NumberFormat("en-NG", {
        style: "currency",
        currency: "NGN",
        minimumFractionDigits: 2
    }).format(amount);
}

// Safely display text received from the backend
function escapeHTML(value) {
    return String(value ?? "").replace(/[&<>"']/g, character => {
        const characters = {
            "&": "&amp;",
            "<": "&lt;",
            ">": "&gt;",
            '"': "&quot;",
            "'": "&#039;"
        };

        return characters[character];
    });
}

// Display dashboard information
async function loadDashboard() {
    try {
        const response = await fetch(`${API_URL}/dashboard`);

        if (!response.ok) {
            throw new Error("Could not load dashboard information");
        }

        const data = await response.json();

        document.getElementById("total-products").textContent =
            data.totalProducts;

        document.getElementById("total-stock").textContent =
            data.totalStock;

        document.getElementById("low-stock").textContent =
            data.lowStockProducts;

        document.getElementById("total-revenue").textContent =
            formatMoney(data.totalRevenue);

        document.getElementById("gross-profit").textContent =
            formatMoney(data.grossProfit);

        document.getElementById("total-sales").textContent =
            data.totalSales;

    } catch (error) {
        console.error("Dashboard error:", error);

        document.getElementById("total-products").textContent = "Error";
        document.getElementById("total-stock").textContent = "Error";
        document.getElementById("low-stock").textContent = "Error";
        document.getElementById("total-revenue").textContent = "Error";
        document.getElementById("gross-profit").textContent = "Error";
        document.getElementById("total-sales").textContent = "Error";
    }
}

// Build the Products page
function setupProductsPage() {
    const container = document.getElementById("products-content");

    container.innerHTML = `
        <div class="products-toolbar">
            <div class="search-area">
                <input
                    type="text"
                    id="product-search"
                    placeholder="Search by name, brand, SKU or barcode..."
                >

                <button type="button" id="search-products-btn">
                    Search
                </button>

                <button type="button" id="clear-search-btn" class="secondary-btn">
                    Clear
                </button>
            </div>

            <button type="button" id="add-product-btn" class="primary-btn">
                + Add Product
            </button>
        </div>

        <div id="product-message"></div>

        <div id="product-form-container" class="product-form-container hidden">
            <h3 id="product-form-title">Register New Product</h3>

            <form id="product-form">

                <div class="product-form-grid">

                    <div class="form-group">
                        <label for="product-name">Product Name *</label>
                        <input type="text" id="product-name" required>
                    </div>

                    <div class="form-group">
                        <label for="product-brand">Brand</label>
                        <input type="text" id="product-brand">
                    </div>

                    <div class="form-group">
                        <label for="product-category">Category *</label>
                        <input type="text" id="product-category" required>
                    </div>

                    <div class="form-group">
                        <label for="product-sku">SKU</label>
                        <input type="text" id="product-sku">
                    </div>

                    <div class="form-group">
                        <label for="product-barcode">Barcode</label>
                        <input type="text" id="product-barcode">
                    </div>

                    <div class="form-group">
                        <label for="product-unit">Unit</label>
                        <input type="text" id="product-unit" placeholder="e.g. piece, carton">
                    </div>

                    <div class="form-group">
                        <label for="product-size">Size</label>
                        <input type="text" id="product-size" placeholder="e.g. 500ml, 1kg">
                    </div>

                    <div class="form-group">
                        <label for="product-purchase-price">Purchase Price (₦) *</label>
                        <input type="number" id="product-purchase-price" min="0" step="0.01" required>
                    </div>

                    <div class="form-group">
                        <label for="product-selling-price">Selling Price (₦) *</label>
                        <input type="number" id="product-selling-price" min="0" step="0.01" required>
                    </div>

                    <div class="form-group">
                        <label for="product-quantity">Quantity *</label>
                        <input type="number" id="product-quantity" min="0" step="1" required>
                    </div>

                    <div class="form-group">
                        <label for="product-minimum-stock">Minimum Stock *</label>
                        <input type="number" id="product-minimum-stock" min="0" step="1" required>
                    </div>

                    <div class="form-group">
                        <label for="product-expiry-date">Expiry Date</label>
                        <input type="date" id="product-expiry-date">
                    </div>

                    <div class="form-group">
                        <label for="product-supplier">Supplier</label>
                        <input type="text" id="product-supplier">
                    </div>

                </div>

                <div class="form-actions">
                    <button type="submit" class="primary-btn" id="save-product-btn">
                        Save Product
                    </button>

                    <button type="button" id="cancel-product-btn" class="secondary-btn">
                        Cancel
                    </button>
                </div>

            </form>
        </div>

        <div class="table-container">
            <table class="products-table">
                <thead>
                    <tr>
                        <th>ID</th>
                        <th>Product</th>
                        <th>Category</th>
                        <th>SKU</th>
                        <th>Purchase Price</th>
                        <th>Selling Price</th>
                        <th>Quantity</th>
                        <th>Expiry Date</th>
                        <th>Status</th>
                        <th>Actions</th>
                    </tr>
                </thead>

                <tbody id="products-table-body">
                    <tr>
                        <td colspan="10">Loading products...</td>
                    </tr>
                </tbody>
            </table>
        </div>
    `;

    document.getElementById("add-product-btn").addEventListener("click", function() {
        openProductForm();
    });

    document.getElementById("cancel-product-btn").addEventListener("click", function() {
        closeProductForm();
    });

    document.getElementById("product-form").addEventListener("submit", saveProduct);

    document.getElementById("search-products-btn").addEventListener("click", function() {
        searchProducts();
    });

    document.getElementById("product-search").addEventListener("keydown", function(event) {
        if (event.key === "Enter") {
            event.preventDefault();
            searchProducts();
        }
    });

    document.getElementById("clear-search-btn").addEventListener("click", function() {
        document.getElementById("product-search").value = "";
        loadProducts();
    });

    document.getElementById("products-table-body").addEventListener("click", handleProductActions);

    loadProducts();
}

// Get products from the backend
async function loadProducts() {
    const tableBody = document.getElementById("products-table-body");

    tableBody.innerHTML = `
        <tr>
            <td colspan="10">Loading products...</td>
        </tr>
    `;

    try {
        const response = await fetch(`${API_URL}/products`);

        if (!response.ok) {
            throw new Error(await response.text());
        }

        products = await response.json();

        displayProducts(products);

    } catch (error) {
        console.error("Products error:", error);

        tableBody.innerHTML = `
            <tr>
                <td colspan="10">Could not load products. Check your backend server.</td>
            </tr>
        `;
    }
}

// Display products in the table
function displayProducts(productList) {
    const tableBody = document.getElementById("products-table-body");

    if (productList.length === 0) {
        tableBody.innerHTML = `
            <tr>
                <td colspan="10">No products found.</td>
            </tr>
        `;
        return;
    }

    tableBody.innerHTML = productList.map(product => {
        const isLowStock = product.quantity <= product.minimumStock;

        return `
            <tr>
                <td>${product.id}</td>

                <td>
                    <strong>${escapeHTML(product.name)}</strong>
                    <small class="product-brand">${escapeHTML(product.brand)}</small>
                </td>

                <td>${escapeHTML(product.category)}</td>
                <td>${escapeHTML(product.sku || "-")}</td>
                <td>${formatMoney(product.purchasePrice)}</td>
                <td>${formatMoney(product.sellingPrice)}</td>
                <td>${product.quantity}</td>
                <td>${escapeHTML(product.expiryDate || "-")}</td>

                <td>
                    <span class="${isLowStock ? "stock-low" : "stock-good"}">
                        ${isLowStock ? "Low Stock" : "In Stock"}
                    </span>
                </td>

                <td>
                    <div class="action-buttons">
                        <button
                            type="button"
                            class="edit-btn"
                            data-action="edit"
                            data-id="${product.id}"
                        >
                            Edit
                        </button>

                        <button
                            type="button"
                            class="delete-btn"
                            data-action="delete"
                            data-id="${product.id}"
                        >
                            Delete
                        </button>
                    </div>
                </td>
            </tr>
        `;
    }).join("");
}

// Search for products
async function searchProducts() {
    const query = document.getElementById("product-search").value.trim();

    if (query === "") {
        loadProducts();
        return;
    }

    const tableBody = document.getElementById("products-table-body");

    tableBody.innerHTML = `
        <tr>
            <td colspan="10">Searching...</td>
        </tr>
    `;

    try {
        const response = await fetch(
            `${API_URL}/products/search?q=${encodeURIComponent(query)}`
        );

        if (!response.ok) {
            throw new Error(await response.text());
        }

        const results = await response.json();

        displayProducts(results);

    } catch (error) {
        console.error("Search error:", error);

        tableBody.innerHTML = `
            <tr>
                <td colspan="10">Search failed. Please try again.</td>
            </tr>
        `;
    }
}

// Open the product form
function openProductForm(product = null) {
    const formContainer = document.getElementById("product-form-container");
    const form = document.getElementById("product-form");

    form.reset();

    document.getElementById("product-form-title").textContent =
        product ? "Edit Product" : "Register New Product";

    document.getElementById("save-product-btn").textContent =
        product ? "Update Product" : "Save Product";

    form.dataset.productId = product ? product.id : "";

    if (product) {
        document.getElementById("product-name").value = product.name;
        document.getElementById("product-brand").value = product.brand;
        document.getElementById("product-category").value = product.category;
        document.getElementById("product-sku").value = product.sku;
        document.getElementById("product-barcode").value = product.barcode;
        document.getElementById("product-unit").value = product.unit;
        document.getElementById("product-size").value = product.size;

        document.getElementById("product-purchase-price").value =
            product.purchasePrice;

        document.getElementById("product-selling-price").value =
            product.sellingPrice;

        document.getElementById("product-quantity").value =
            product.quantity;

        document.getElementById("product-minimum-stock").value =
            product.minimumStock;

        document.getElementById("product-expiry-date").value =
            product.expiryDate;

        document.getElementById("product-supplier").value =
            product.supplier;
    }

    formContainer.classList.remove("hidden");
    formContainer.scrollIntoView({ behavior: "smooth" });
}

// Close the product form
function closeProductForm() {
    document.getElementById("product-form-container").classList.add("hidden");
    document.getElementById("product-form").reset();
    document.getElementById("product-form").dataset.productId = "";
}

// Save a new product or update an existing product
async function saveProduct(event) {
    event.preventDefault();

    const form = document.getElementById("product-form");
    const productId = form.dataset.productId;

    const product = {
        name: document.getElementById("product-name").value.trim(),
        brand: document.getElementById("product-brand").value.trim(),
        category: document.getElementById("product-category").value.trim(),
        sku: document.getElementById("product-sku").value.trim(),
        barcode: document.getElementById("product-barcode").value.trim(),
        unit: document.getElementById("product-unit").value.trim(),
        size: document.getElementById("product-size").value.trim(),

        purchasePrice: Number(document.getElementById("product-purchase-price").value),
        sellingPrice: Number(document.getElementById("product-selling-price").value),
        quantity: Number(document.getElementById("product-quantity").value),
        minimumStock: Number(document.getElementById("product-minimum-stock").value),

        expiryDate: document.getElementById("product-expiry-date").value,
        supplier: document.getElementById("product-supplier").value.trim()
    };

    if (product.sellingPrice < product.purchasePrice) {
        showProductMessage(
            "Selling price cannot be less than purchase price.",
            "error"
        );
        return;
    }

    const saveButton = document.getElementById("save-product-btn");
    saveButton.disabled = true;
    saveButton.textContent = "Saving...";

    try {
        const url = productId
            ? `${API_URL}/products/${productId}`
            : `${API_URL}/products`;

        const method = productId ? "PUT" : "POST";

        const response = await fetch(url, {
            method: method,
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify(product)
        });

        if (!response.ok) {
            throw new Error(await response.text());
        }

        showProductMessage(
            productId ? "Product updated successfully!" : "Product added successfully!",
            "success"
        );

        closeProductForm();
        await loadProducts();
        await loadDashboard();

    } catch (error) {
        console.error("Save product error:", error);

        showProductMessage(error.message || "Could not save product.", "error");

    } finally {
        saveButton.disabled = false;
        saveButton.textContent = productId ? "Update Product" : "Save Product";
    }
}

// Handle Edit and Delete buttons
async function handleProductActions(event) {
    const button = event.target.closest("button[data-action]");

    if (!button) {
        return;
    }

    const productId = Number(button.dataset.id);
    const action = button.dataset.action;

    const product = products.find(item => item.id === productId);

    if (action === "edit" && product) {
        openProductForm(product);
    }

    if (action === "delete" && product) {
        await deleteProduct(productId, product.name);
    }
}

// Delete a product
async function deleteProduct(id, name) {
    const confirmed = confirm(`Are you sure you want to delete "${name}"?`);

    if (!confirmed) {
        return;
    }

    try {
        const response = await fetch(`${API_URL}/products/${id}`, {
            method: "DELETE"
        });

        if (!response.ok) {
            throw new Error(await response.text());
        }

        showProductMessage("Product deleted successfully!", "success");

        await loadProducts();
        await loadDashboard();

    } catch (error) {
        console.error("Delete product error:", error);

        showProductMessage(error.message || "Could not delete product.", "error");
    }
}

// Display success and error messages
function showProductMessage(message, type) {
    const messageBox = document.getElementById("product-message");

    messageBox.textContent = message;
    messageBox.className = `product-message ${type}`;

    window.setTimeout(() => {
        messageBox.textContent = "";
        messageBox.className = "";
    }, 5000);
}

// Navigation between pages
function setupNavigation() {
    const navigationLinks = document.querySelectorAll(".nav-link");
    const pages = document.querySelectorAll(".page");
    const pageTitle = document.getElementById("page-title");

    navigationLinks.forEach(link => {
        link.addEventListener("click", function(event) {
            event.preventDefault();

            const selectedPage = this.dataset.page;

            navigationLinks.forEach(nav => {
                nav.classList.remove("active");
            });

            pages.forEach(page => {
                page.classList.remove("active");
            });

            this.classList.add("active");

            const page = document.getElementById(`${selectedPage}-page`);

            if (page) {
                page.classList.add("active");
            }

            pageTitle.textContent = this.textContent.trim();

           if (selectedPage === "products") {
    loadProducts();
}

if (selectedPage === "stock") {
    loadStockProducts();
}
        });
    });
}

// Start the frontend
document.addEventListener("DOMContentLoaded", function() {
    setupNavigation();
    setupProductsPage();
    setupStockPage();
    loadDashboard();
});

// =====================================
// STOCK MANAGEMENT
// =====================================

async function loadStockProducts() {
    const selectors = [
        document.getElementById("stock-in-product"),
        document.getElementById("stock-out-product"),
        document.getElementById("stock-history-product")
    ];

    try {
        const response = await fetch(`${API_URL}/products`);

        if (!response.ok) {
            throw new Error("Failed to load products");
        }

        products = await response.json();

        selectors.forEach(select => {
            if (!select) return;

            select.innerHTML = `
                <option value="">Choose a product</option>
            `;

            products.forEach(product => {
                select.innerHTML += `
                    <option value="${product.id}">
                        ${escapeHTML(product.name)} (Stock: ${product.quantity})
                    </option>
                `;
            });
        });

    } catch (error) {
        console.error("Stock products error:", error);
        showStockMessage("Could not load products.", "error");
    }
}


// Display stock messages
function showStockMessage(message, type) {
    const messageBox = document.getElementById("stock-message");

    if (!messageBox) return;

    messageBox.textContent = message;
    messageBox.className = `product-message ${type}`;
}


// Handle Stock In and Stock Out
async function handleStockMovement(event, movementType) {
    event.preventDefault();

    const isStockIn = movementType === "stock-in";

    const productId = document.getElementById(
        isStockIn ? "stock-in-product" : "stock-out-product"
    ).value;

    const quantity = Number(document.getElementById(
        isStockIn ? "stock-in-quantity" : "stock-out-quantity"
    ).value);

    const reason = document.getElementById(
        isStockIn ? "stock-in-reason" : "stock-out-reason"
    ).value.trim();

    const form = event.currentTarget;
    const button = form.querySelector("button[type='submit']");

    if (!productId || !Number.isInteger(quantity) || quantity <= 0) {
        showStockMessage("Select a product and enter a valid quantity.", "error");
        return;
    }

    button.disabled = true;
    button.textContent = "Processing...";

    try {
        const response = await fetch(
            `${API_URL}/products/${productId}/${movementType}`,
            {
                method: "POST",
                headers: {
                    "Content-Type": "application/json"
                },
                body: JSON.stringify({
                    quantity: quantity,
                    reason: reason
                })
            }
        );

        if (!response.ok) {
            throw new Error(await response.text());
        }

        const updatedProduct = await response.json();

        showStockMessage(
            `${updatedProduct.name} stock updated successfully. New quantity: ${updatedProduct.quantity}`,
            "success"
        );

        form.reset();

        await loadStockProducts();
        await loadProducts();

        const historySelect = document.getElementById("stock-history-product");
        historySelect.value = productId;

        await loadStockHistory(productId);

    } catch (error) {
        console.error("Stock movement error:", error);
        showStockMessage(error.message || "Stock update failed.", "error");

    } finally {
        button.disabled = false;
        button.textContent = isStockIn ? "Add Stock" : "Remove Stock";
    }
}


// Load stock movement history
async function loadStockHistory(productId) {
    const tableBody = document.getElementById("stock-history-table");

    if (!productId) {
        tableBody.innerHTML = `
            <tr>
                <td colspan="7">Select a product to view its history.</td>
            </tr>
        `;
        return;
    }

    tableBody.innerHTML = `
        <tr>
            <td colspan="7">Loading stock history...</td>
        </tr>
    `;

    try {
        const response = await fetch(
            `${API_URL}/products/${productId}/stock-movements`
        );

        if (!response.ok) {
            throw new Error("Failed to load stock history");
        }

        const movements = await response.json();

        if (!movements.length) {
            tableBody.innerHTML = `
                <tr>
                    <td colspan="7">No stock movements found.</td>
                </tr>
            `;
            return;
        }

        const selectedProduct = products.find(
            product => String(product.id) === String(productId)
        );

        tableBody.innerHTML = movements.map(movement => `
            <tr>
                <td>${new Date(movement.createdAt).toLocaleString()}</td>
                <td>${escapeHTML(selectedProduct?.name || "Unknown")}</td>
                <td>${escapeHTML(movement.type)}</td>
                <td>${movement.quantity}</td>
                <td>${movement.previousStock}</td>
                <td>${movement.newStock}</td>
                <td>${escapeHTML(movement.reason || "")}</td>
            </tr>
        `).join("");

    } catch (error) {
        console.error("Stock history error:", error);

        tableBody.innerHTML = `
            <tr>
                <td colspan="7">Could not load stock history.</td>
            </tr>
        `;
    }
}


// Set up stock page events
function setupStockPage() {
    const stockInForm = document.getElementById("stock-in-form");
    const stockOutForm = document.getElementById("stock-out-form");
    const historySelect = document.getElementById("stock-history-product");

    if (!stockInForm || !stockOutForm || !historySelect) return;

    stockInForm.addEventListener("submit", function(event) {
        handleStockMovement(event, "stock-in");
    });

    stockOutForm.addEventListener("submit", function(event) {
        handleStockMovement(event, "stock-out");
    });

    historySelect.addEventListener("change", function() {
        loadStockHistory(this.value);
    });
}
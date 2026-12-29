package contract

// The workflow layer: the page graph of dine, declared the same way Spec declares the data graph.
//
// Spec (spec.go) is the entity layer: tables, fields and relationships. Workflow (this file) is the
// page layer: the states a user can be in and the moves between them. The build container decides what
// each layer generates — entities become tables, CRUD handlers and the default list/view/edit/create
// pages; the workflow becomes routes, link helpers and one page template per page type.
//
// The build reads this file for the pages and their routes; spec.go stays the root of the data.
//
// Page templates (contract.Page in grace/contract/spec.go) live in ui/shared/page/: the default
// gohtml.page.xyz comes from buckysoap, and overrides bind to a page with a first-line
// {{/* @page: XxxPage */}} annotation.
//
// Conventions
//
//   - Workflow is the root. Every interface reachable from it is a page; page type names end in "Page".
//   - A method without arguments that returns an entity (or a slice of entities) from spec.go is page
//     data. It is read-only and lazily loaded: the template pulls only what it renders.
//   - A method that returns another page is a transition. Its arguments are the target page's
//     parameters; every transition into the same page must pass the same parameter types.
//   - A page's state is exactly the parameters it was entered with. Page data is loaded from that state
//     (RecipePage(MenuItemID) → MenuItem() loads the MenuItem with that ID).
//   - "Back" is a browser history step, never a declared transition.
//   - Entities keep their implicit default pages (/x, /x/{id}, /x/edit/{id}, /x/create). A page that
//     is rendered by one of those routes says so with @ui: route="..."; the route of any other page
//     defaults to /<snake name without "Page">/{<snake param type>}...
//
// Annotations
//
//	page:        // XxxPage @ui: route="/x/{x_id}", title="..."
//	transition:  // Name @ui: label="...", icon="<bootstrap icon>", group="...",
//	             //           args="<constant>,...",   bind parameters to constants
//	             //           from="<data path>,...",  bind parameters from page data / the current row
//	             //           action="<service/api command>", confirm="...",  write, then move
//	             //           placement="header" | "footer" | "inline" | "sidebar",
//	             //           target="content" | "panel" | "modal"
//
// Parameter binding, first match wins: args → from → the current row when the transition is used inside
// a range over page data (by type, e.g. MenuItemID of the MenuItem row) → the page's own state (by type).
// Writes only ever happen on a transition with an action; page data is read-only. An action is a command in
// service/public (api.Commands, "<type>.<action>") or the archetype's create, update/mutation and delete;
// it writes the page's type, and a page of the composed TabSummary writes Tab.
//
// No template writes a URL. Shared templates move through {{ $.Workflow.Transition "Page" "Move" }}, the
// generic per-type templates through {{ .Moves }} (each type's own list, view, edit and create pages).
// The root's moves with placement="sidebar" are the sidebar, grouped into its sections by group.

// Recipe is the menu filter of MenuPage: the lowercase RecipeType.Name ("drink" | "food").
type Recipe string

// Workflow is the root of the page graph, as Spec is the root of the data graph.
// Workflow @xyz: value="SettledPaymentsForShift(id int) = filter(table(Payment), .ShiftID == id and .PaymentStatus == 'settled')"
// Workflow @xyz: value="ClosedShiftIDs = map(filter(table(Shift), !.Active), .ShiftID)"
// Workflow @xyz: value="ShiftRowForID(id int) = first(filter(table(Shift), .ShiftID == id))"
// Workflow @xyz: value="ShiftCloseoutRows = map(ClosedShiftIDs, ({ShiftCloseoutID: #index + 1, ShiftID: #, StaffID: ShiftRowForID(#).StaffID, BusinessDate: date(format_date(ShiftRowForID(#).StartedAt)), NetSales: sum(SettledPaymentsForShift(#), .Amount), Tips: sum(SettledPaymentsForShift(#), .TipAmount), CashPayments: sum(filter(SettledPaymentsForShift(#), .PaymentMethod == 'cash'), .Amount), CashTips: sum(filter(SettledPaymentsForShift(#), .PaymentMethod == 'cash'), .TipAmount), OtherPayments: sum(filter(SettledPaymentsForShift(#), .PaymentMethod != 'cash'), .Amount), PaymentCount: len(SettledPaymentsForShift(#)), TabCount: len(distinct(map(SettledPaymentsForShift(#), .TabID))), OpeningCash: ShiftRowForID(#).OpeningCash, ClosingCash: ShiftRowForID(#).ClosingCash, CashVariance: ShiftRowForID(#).ClosingCash - ShiftRowForID(#).OpeningCash - sum(filter(SettledPaymentsForShift(#), .PaymentMethod == 'cash'), .Amount) - sum(filter(SettledPaymentsForShift(#), .PaymentMethod == 'cash'), .TipAmount), LastUpdate: now()}))"
// Workflow @xyz: value="SalesDayPayments(key string) = filter(table(Payment), .PaymentStatus == 'settled' and format_date(.PaidAt) == key)"
// Workflow @xyz: value="SalesDayKeys = sort_by(distinct(map(filter(table(Payment), .PaymentStatus == 'settled'), format_date(.PaidAt))), #, false)"
// Workflow @xyz: value="SalesDayRows = map(SalesDayKeys, ({SalesDayID: #index + 1, BusinessDate: date(#), NetSales: sum(SalesDayPayments(#), .Amount), TipTotal: sum(SalesDayPayments(#), .TipAmount), PaymentCount: len(SalesDayPayments(#)), TabCount: len(distinct(map(SalesDayPayments(#), .TabID))), LastUpdate: now()}))"
type Workflow interface {
	Home() HomePage
}

// HomePage @ui: route="/", title="Dine"
// The role dashboard: Server, Bartender and Kitchen columns, and the sidebar every page shows.
type HomePage interface {
	// OpenTab @ui: label="Open Tab", icon="plus-circle", group="Server"
	OpenTab() TabCreatePage
	// ActiveTabs @ui: label="Active Tabs", icon="receipt", group="Server"
	ActiveTabs() TabListPage
	// Floor @ui: label="Tables", icon="grid-3x3-gap", group="Server"
	Floor() FloorPage
	// BarTickets @ui: label="Drink Queue", icon="list-check", group="Bartender"
	BarTickets() TicketsPage
	// DrinkMenu @ui: label="Drink Menu", icon="menu-button-wide", group="Bartender", args="drink"
	DrinkMenu(Recipe) MenuPage
	// Stock @ui: label="Check Stock", icon="boxes", group="Bartender"
	Stock() StockPage
	// KitchenTickets @ui: label="Food Queue", icon="fire", group="Kitchen"
	KitchenTickets() TicketsPage
	// FoodMenu @ui: label="Food Recipes", icon="egg-fried", group="Kitchen", args="food"
	FoodMenu(Recipe) MenuPage

	// SideTables @ui: label="Tables", icon="grid-3x3-gap", group="Service", placement="sidebar"
	SideTables() FloorPage
	// SideTabs @ui: label="Open Tabs", icon="receipt", group="Service", placement="sidebar"
	SideTabs() TabListPage
	// SideTabItems @ui: label="Tab Items", icon="list-check", group="Service", placement="sidebar"
	SideTabItems() TicketsPage
	// SideDrinkQueue @ui: label="Drink Queue", icon="cup-straw", group="Bar", placement="sidebar"
	SideDrinkQueue() TicketsPage
	// SideDrinkMenu @ui: label="Drink Menu", icon="menu-button-wide", group="Bar", placement="sidebar", args="drink"
	SideDrinkMenu(Recipe) MenuPage
	// SideRecipeLines @ui: label="Recipes", icon="journal-text", group="Bar", placement="sidebar"
	SideRecipeLines() RecipeLinesPage
	// SideFoodQueue @ui: label="Food Queue", icon="fire", group="Kitchen", placement="sidebar"
	SideFoodQueue() TicketsPage
	// SideFoodMenu @ui: label="Food Recipes", icon="egg-fried", group="Kitchen", placement="sidebar", args="food"
	SideFoodMenu(Recipe) MenuPage
	// SideStock @ui: label="Stock Levels", icon="boxes", group="Inventory", placement="sidebar"
	SideStock() StockPage
	// SideIngredients @ui: label="Ingredients", icon="droplet", group="Inventory", placement="sidebar"
	SideIngredients() IngredientsPage
	// SideCategories @ui: label="Categories", icon="tags", group="Admin", placement="sidebar"
	SideCategories() CategoriesPage
	// SideTiers @ui: label="Tickets", icon="tag", group="Admin", placement="sidebar"
	SideTiers() TiersPage
	// SideTechniques @ui: label="Techniques", icon="shuffle", group="Admin", placement="sidebar"
	SideTechniques() TechniquesPage
	// SideRecipeTypes @ui: label="Recipe Types", icon="journal-bookmark", group="Admin", placement="sidebar"
	SideRecipeTypes() RecipeTypesPage
	// SideItemStatuses @ui: label="Item Statuses", icon="check-circle", group="Admin", placement="sidebar"
	SideItemStatuses() ItemStatusesPage
	// SidePayments @ui: label="Payments", icon="credit-card", group="Service", placement="sidebar"
	SidePayments() PaymentsPage
	// SideShifts @ui: label="Shifts", icon="clock-history", group="Service", placement="sidebar"
	SideShifts() ShiftsPage
	// SideShiftCloseouts @ui: label="Shift closeouts", icon="cash-coin", group="Reports", placement="sidebar"
	SideShiftCloseouts() ShiftCloseoutsPage
	// SideSalesDays @ui: label="Daily sales", icon="graph-up", group="Reports", placement="sidebar"
	SideSalesDays() SalesDaysPage
	// SideStaff @ui: label="Staff", icon="person-badge", group="Admin", placement="sidebar"
	SideStaff() StaffMembersPage
	// SideModifiers @ui: label="Modifiers", icon="sliders", group="Admin", placement="sidebar"
	SideModifiers() ModifiersPage
	// SideMenuItemModifiers @ui: label="Menu modifier links", icon="link-45deg", group="Admin", placement="sidebar"
	SideMenuItemModifiers() MenuItemModifiersPage
	// SideMenuAvailability @ui: label="Local 86 list", icon="slash-circle", group="Service", placement="sidebar"
	SideMenuAvailability() MenuAvailabilityPage
}

// FloorPage @ui: route="/service_table", title="Floor Plan"
type FloorPage interface {
	ServiceTables() []ServiceTable
	// Table @ui: label="Open table", icon="grid-3x3-gap"
	Table(ServiceTableID) TablePage
}

// TablePage @ui: route="/service_table/{service_table_id}"
type TablePage interface {
	ServiceTable() ServiceTable
	// OpenTab @ui: label="Open New Tab", icon="plus-circle-fill"
	OpenTab() TabCreatePage
	// ActiveTabs @ui: label="View Open Tabs", icon="receipt"
	ActiveTabs() TabListPage
	// DrinkMenu @ui: label="Browse Menu", icon="menu-button-wide", args="drink"
	DrinkMenu(Recipe) MenuPage
	// Floor @ui: label="Back to Floor Plan", icon="arrow-left", placement="footer"
	Floor() FloorPage
}

// TabCreatePage @ui: route="/tab/create", title="Open Tab"
type TabCreatePage interface {
	ServiceTables() []ServiceTable
	OpenShifts() []Shift
	// Open @ui: label="Open Tab", icon="check2", action="open"
	// Open @xyz: create="Tab(ServiceTableID = Input.ServiceTableID, ShiftID = Input.ShiftID, GuestCount = Input.GuestCount, Active = true, OpenedAt = now(), LastUpdate = now())"
	// Open @xyz: guard="exists(ServiceTable)", refuse="404:no table {ServiceTableID}"
	// Open @xyz: guard="exists(Shift) and Shift.Active", refuse="409:select an open shift"
	// Open @xyz: guard="GuestCount >= 1", refuse="400:a tab needs at least one guest"
	// Open @xyz: guard="!any(ServiceTable.Tabs, .Active)", refuse="409:{ServiceTable.Name} already has open tab {max(map(filter(ServiceTable.Tabs, .Active), .TabID))}"
	Open() TabListPage
}

// TabListPage @ui: route="/tab_summary", title="Active Tabs"
// The tabs with their running totals (TabSummary).
type TabListPage interface {
	Tabs() []TabSummary
	// OpenTab @ui: label="Open Tab", icon="plus-circle"
	OpenTab() TabCreatePage
	// Tab @ui: label="Tab", icon="receipt"
	Tab(TabID) TabPage
}

// An action writes the row of the page it is on and moves to that row's page, so its key is the page
// state: TabPage, TicketPage and StockItemPage are the type's own view pages, and the generic view
// template shows their moves.

// TabPage @ui: route="/tab_summary/{tab_id}", title="Tab"
// One tab with its totals. Closing it writes the Tab (TabSummary is composed of it), declared move "tab.close":
// only an active tab whose items are all delivered or void closes.
type TabPage interface {
	Tab() TabSummary
	// Tabs @ui: label="Active Tabs", icon="arrow-left"
	Tabs() TabListPage
	// Close @ui: label="Close tab", icon="x-circle", action="close", confirm="Close this tab?", placement="footer"
	// Close @xyz: guard="Active", refuse="409:tab {TabID} is already closed"
	// Close @xyz: guard="OpenCount == 0", refuse="409:tab {TabID} has {OpenCount} items not yet delivered"
	// Close @xyz: guard="BalanceDue == 0", refuse="409:tab {TabID} has an unpaid balance"
	// Close @xyz: set="Active = false; LastUpdate = now()"
	Close(TabID) TabPage
	// RecordPayment @ui: label="Record payment", icon="credit-card", placement="footer"
	RecordPayment(TabID) PaymentCreatePage
	// ViewPayments @ui: label="Payments", icon="cash-coin", placement="footer"
	ViewPayments(TabID) TabPaymentsPage
}

// TabPaymentsPage @ui: route="/tab_summary/{tab_id}/payments", title="Tab payments"
// TabPaymentsPage @xyz: value="TabPayments = filter(table(Payment), .TabID == TabID)"
type TabPaymentsPage interface {
	Payments() []Payment
	// Tab @ui: label="Back to tab", icon="arrow-left"
	Tab(TabID) TabPage
	// RecordPayment @ui: label="Record payment", icon="plus-circle"
	RecordPayment(TabID) PaymentCreatePage
}

// PaymentCreatePage @ui: route="/payment/create/{tab_id}", title="Record payment"
type PaymentCreatePage interface {
	Tab() TabSummary
	OpenShifts() []Shift
	// Record @ui: label="Record payment", icon="check2", action="record"
	// Record @xyz: guard="Input.Amount > 0", refuse="400:payment amount must be positive"
	// Record @xyz: guard="Input.TipAmount >= 0", refuse="400:tip cannot be negative"
	// Record @xyz: guard="exists(Tab)", refuse="404:no tab {TabID}"
	// Record @xyz: guard="Amount <= sum(filter(Tab.Items, .ItemStatusID != 5), .Quantity * (.MenuItem.Ticket.Price + sum(.Modifiers, .Quantity * .PriceAdjustment))) - sum(filter(Tab.Payments, .PaymentStatus == 'settled'), .Amount)", refuse="409:payment exceeds balance due"
	// Record @xyz: guard="Input.PaymentMethod == 'cash' or Input.PaymentMethod == 'card' or Input.PaymentMethod == 'other'", refuse="400:select a supported payment method"
	// Record @xyz: guard="exists(Shift) and Shift.Active", refuse="409:select an open shift"
	// Record @xyz: create="Payment(TabID=Input.TabID, ShiftID=Input.ShiftID, Amount=Input.Amount, TipAmount=Input.TipAmount, PaymentMethod=Input.PaymentMethod, PaymentStatus='settled', PaidAt=now(), LastUpdate=now())"
	Record(TabID) TabPage
	Cancel(TabID) TabPage
}

// PaymentsPage @ui: route="/payment?length=100", title="Payments"
type PaymentsPage interface {
	Payments() []Payment
}

// ShiftsPage @ui: route="/shift?length=100", title="Shifts"
type ShiftsPage interface {
	Shifts() []Shift
	Start() ShiftCreatePage
	Shift(ShiftID) ShiftPage
}

// ShiftCreatePage @ui: route="/shift/create", title="Start shift"
type ShiftCreatePage interface {
	StaffMembers() []Staff
	// Open @ui: label="Start shift", icon="play-circle", action="start"
	// Open @xyz: guard="exists(Staff) and Staff.Active", refuse="409:select an active staff member"
	// Open @xyz: create="Shift(StaffID=Input.StaffID, StartedAt=now(), OpeningCash=Input.OpeningCash, Active=true, LastUpdate=now())"
	Open() ShiftsPage
}

// ShiftPage @ui: route="/shift/{shift_id}", title="Shift"
type ShiftPage interface {
	Shift() Shift
	Shifts() ShiftsPage
	// Close @ui: label="Close shift", icon="stop-circle", action="close", confirm="Close this shift?", placement="footer"
	// Close @xyz: guard="Active", refuse="409:shift is already closed"
	// Close @xyz: guard="!any(Tabs, .Active)", refuse="409:close active tabs before closing the shift"
	// Close @xyz: guard="Input.ClosingCash >= 0", refuse="400:closing cash cannot be negative"
	// Close @xyz: set="ClosingCash=Input.ClosingCash; ClosedAt=now(); Active=false; LastUpdate=now()"
	Close(ShiftID) ShiftPage
}

// ShiftCloseoutsPage @ui: route="/shift_closeout?length=100", title="Shift closeouts"
type ShiftCloseoutsPage interface {
	ShiftCloseouts() []ShiftCloseout
}

// SalesDaysPage @ui: route="/sales_day?length=100", title="Daily sales"
type SalesDaysPage interface {
	SalesDays() []SalesDay
}

// StaffMembersPage @ui: route="/staff?length=100", title="Staff"
type StaffMembersPage interface {
	StaffMembers() []Staff
}

// ModifiersPage @ui: route="/modifier?length=100", title="Modifiers"
type ModifiersPage interface {
	Modifiers() []Modifier
}

// MenuItemModifiersPage @ui: route="/menu_item_modifier?length=100", title="Menu item modifiers"
type MenuItemModifiersPage interface {
	MenuItemModifiers() []MenuItemModifier
}

// MenuAvailabilityPage @ui: route="/menu/availability", title="Local 86 list"
type MenuAvailabilityPage interface {
	MenuItemAvailabilities() []MenuItemAvailability
}

// TabItemModifiersPage @ui: route="/tab_item_modifier/create/{tab_item_id}", title="Ticket modifiers"
// TabItemModifiersPage @xyz: value="AvailableMenuModifiers = let items = map(filter(table(TabItem), .TabItemID == TabItemID), .MenuItemID); filter(table(MenuItemModifier), .MenuItemID in items)"
type TabItemModifiersPage interface {
	TabItem() TabItem
	// Ticket @ui: label="Back to ticket", icon="arrow-left"
	Ticket(TabItemID) TicketPage
	// Add @ui: label="Add modifier", icon="plus-circle", action="add"
	// Add @xyz: guard="Input.Quantity > 0", refuse="400:modifier quantity must be positive"
	// Add @xyz: guard="exists(TabItem) and exists(Modifier)", refuse="404:no such ticket or modifier"
	// Add @xyz: guard="any(TabItem.MenuItem.Modifiers, .ModifierID == ModifierID)", refuse="409:modifier is not available for this menu item"
	// Add @xyz: guard="PriceAdjustment == Modifier.PriceAdjustment", refuse="409:modifier price changed; reload the ticket"
	// Add @xyz: create="TabItemModifier(TabItemID=Input.TabItemID, ModifierID=Input.ModifierID, Quantity=Input.Quantity, PriceAdjustment=Input.PriceAdjustment, LastUpdate=now())"
	Add(TabItemID) TicketPage
}

// TicketsPage @ui: route="/tab_item", title="Tickets"
type TicketsPage interface {
	TabItems() []TabItem
	// Ticket @ui: label="Ticket", icon="tag"
	Ticket(TabItemID) TicketPage
}

// TicketPage @ui: route="/tab_item/{tab_item_id}", title="Ticket"
// One ticket. Next status moves it along Queued → In Progress → Ready → Delivered (item statuses 1-4,
// data/item_status.tsv; 5 is Void), declared move "tab_item.advance".
type TicketPage interface {
	TabItem() TabItem
	// Queue @ui: label="Tickets", icon="arrow-left"
	Queue() TicketsPage
	// Modifiers @ui: label="Modifiers", icon="sliders"
	Modifiers(TabItemID) TabItemModifiersPage
	// Advance @ui: label="Next status", icon="arrow-right-circle", action="advance", placement="footer"
	// Advance @xyz: guard="ItemStatusID >= 1 and ItemStatusID < 4", refuse="409:ticket {TabItemID} is delivered or void"
	// Advance @xyz: set="ItemStatusID = ItemStatusID + 1; LastUpdate = now()"
	Advance(TabItemID) TicketPage
}

// StockPage @ui: route="/ingredient_stock", title="Stock"
type StockPage interface {
	IngredientStocks() []IngredientStock
	// Item @ui: label="Stock line", icon="box"
	Item(IngredientStockID) StockItemPage
}

// StockItemPage @ui: route="/ingredient_stock/{ingredient_stock_id}", title="Stock"
// One stock line. Restock tops it up to its par level, declared move "ingredient_stock.restock"; at or
// above par it writes nothing.
type StockItemPage interface {
	IngredientStock() IngredientStock
	// Stock @ui: label="Stock", icon="arrow-left"
	Stock() StockPage
	// Restock @ui: label="Restock to par", icon="box-arrow-in-down", action="restock", placement="footer"
	// Restock @xyz: guard="Quantity < ParLevel", refuse="200:at or above par"
	// Restock @xyz: set="Quantity = ParLevel; LastUpdate = now()"
	Restock(IngredientStockID) StockItemPage
}

// MenuPage @ui: route="/menu_item?length=1000&recipe={recipe}", title="Menu"
// Venues are the top-level tabs; each lists its MenuItems.
type MenuPage interface {
	Venues() []Venue
	// Home @ui: label="Home", icon="house"
	Home() HomePage
	// Recipe @ui: label="Recipe", icon="journal-text"
	Recipe(MenuItemID) RecipePage
	// Edit @ui: label="Edit", icon="pencil"
	Edit(MenuItemID) RecipeEditPage
	// NewDrink @ui: label="New drink", icon="plus-lg", args="drink"
	NewDrink(Recipe) RecipeCreatePage
	// NewDish @ui: label="New dish", icon="plus-lg", args="food"
	NewDish(Recipe) RecipeCreatePage
}

// RecipePage shows one recipe card: ingredient lines, then steps. New page, default route /recipe/{menu_item_id}.
// RecipePage @xyz: value="LocalAvailability = filter(table(MenuItemAvailability), .MenuItemID == MenuItemID)"
type RecipePage interface {
	MenuItem() MenuItemCard
	// Edit @ui: label="Edit Recipe", icon="pencil", placement="footer"
	Edit(MenuItemID) RecipeEditPage
	// Menu @ui: label="Menu", icon="cup-straw", from="MenuItem.RecipeType.Name|snake"
	Menu(Recipe) MenuPage
}

// RecipeEditPage @ui: route="/menu_item/edit/{menu_item_id}", title="Edit Recipe"
// The recipe editor runs Save and Delete itself: it posts the whole recipe graph as one change, then
// moves to the menu of the recipe's type (the move's target route, bound from the editor's recipe type).
type RecipeEditPage interface {
	MenuItem() MenuItem
	// Save @ui: label="Save recipe", icon="check2", action="mutation", from="MenuItem.RecipeType.Name|snake"
	Save(Recipe) MenuPage
	// Delete @ui: label="Delete", icon="trash", action="delete", confirm="Delete this recipe?", from="MenuItem.RecipeType.Name|snake"
	Delete(Recipe) MenuPage
}

// RecipeCreatePage @ui: route="/menu_item/create?recipe={recipe}", title="New Recipe"
type RecipeCreatePage interface {
	// Save @ui: label="Save recipe", icon="check2", action="mutation"
	Save(Recipe) MenuPage
}

// The catalog pages of the sidebar: the types' own list pages.

// RecipeLinesPage @ui: route="/menu_item_ingredient", title="Recipe lines"
type RecipeLinesPage interface {
	MenuItemIngredients() []MenuItemIngredient
}

// IngredientsPage @ui: route="/ingredient", title="Ingredients"
type IngredientsPage interface {
	Ingredients() []Ingredient
}

// CategoriesPage @ui: route="/menu_category", title="Categories"
type CategoriesPage interface {
	MenuCategories() []MenuCategory
}

// TiersPage @ui: route="/ticket", title="Tickets"
type TiersPage interface {
	Tickets() []Ticket
}

// TechniquesPage @ui: route="/technique", title="Techniques"
type TechniquesPage interface {
	Techniques() []Technique
}

// RecipeTypesPage @ui: route="/recipe_type", title="Recipe Types"
type RecipeTypesPage interface {
	RecipeTypes() []RecipeType
}

// ItemStatusesPage @ui: route="/item_status", title="Item Statuses"
type ItemStatusesPage interface {
	ItemStatuses() []ItemStatus
}

// MenuAvailabilityPage @ui: route="/menu_item_availability?length=100", title="Local 86 list"
type MenuAvailabilityPage interface {
	MenuItemAvailabilities() []MenuItemAvailability
}

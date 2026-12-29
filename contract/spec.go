package contract

import "time"

type Active bool
type Capacity int16
type Count int32
type CreatedAt time.Time
type Description string
type Garnish string
type GlassID int32
type GuestCount int16
type IngredientID int32
type IngredientStockID int32
type ItemStatusID int32
type LastUpdate time.Time
type MenuCategoryID int32
type MenuItemID int32
type MenuItemAvailabilityID int32
type MenuItemIngredientID int32
type MenuItemModifierID int32
type ModifierID int32
type Minutes int16
type Name string
type Notes string
type OpenedAt time.Time
type PhotoName string
type Price float64
type PriceAdjustment float64
type PaymentID int32
type PaymentMethod string
type PaymentStatus string
type StaffID int32
type ShiftID int32
type ShiftCloseoutID int32
type SalesDayID int32
type BusinessDate time.Time
type TabItemModifierID int32
type Quantity float64
type RecipeStepID int32
type RecipeTypeID int32
type ServiceTableID int32
type Servings int16
type SortOrder int16
type Source string
type TabID int32
type TabItemID int32
type TechniqueID int32
type TicketID int32
type Unit string
type MenuItemVenueID int32
type VenueID int32

type Spec interface {
	// ServiceTable @ui: sidebar_icon="grid-3x3-gap"
	ServiceTable() ServiceTable
	// Tab @ui: sidebar_icon="receipt"
	Tab() Tab
	// TabItem @ui: sidebar_icon="list-check"
	TabItem() TabItem
	// Payment @ui: sidebar_icon="credit-card"
	Payment() Payment
	// Staff @ui: sidebar_icon="person-badge"
	Staff() Staff
	// Shift @ui: sidebar_icon="clock-history"
	Shift() Shift
	// Modifier @ui: sidebar_icon="sliders"
	Modifier() Modifier
	// MenuItemModifier @ui: sidebar_icon="link-45deg"
	MenuItemModifier() MenuItemModifier
	// TabItemModifier @ui: sidebar_icon="plus-square"
	TabItemModifier() TabItemModifier
	// ShiftCloseout @ui: sidebar_icon="cash-coin"
	ShiftCloseout() ShiftCloseout
	// SalesDay @ui: sidebar_icon="graph-up"
	SalesDay() SalesDay
	// ItemStatus @ui: sidebar_icon="check-circle"
	ItemStatus() ItemStatus
	// MenuItem @ui: sidebar_icon="cup-straw"
	MenuItem() MenuItem
	// MenuItemAvailability @ui: sidebar_icon="slash-circle", group="Admin"
	MenuItemAvailability() MenuItemAvailability
	// MenuCategory @ui: sidebar_icon="tags"
	MenuCategory() MenuCategory
	// MenuItemIngredient @ui: sidebar_icon="list-ul"
	MenuItemIngredient() MenuItemIngredient
	// Ingredient @ui: sidebar_icon="droplet"
	Ingredient() Ingredient
	// IngredientStock @ui: sidebar_icon="boxes"
	IngredientStock() IngredientStock
	// Ticket @ui: sidebar_icon="tag"
	Ticket() Ticket
	// Technique @ui: sidebar_icon="shuffle"
	Technique() Technique
	// Venue @ui: sidebar_icon="shop"
	Venue() Venue
	// MenuItemVenue @ui: sidebar_icon="link-45deg"
	MenuItemVenue() MenuItemVenue
	// Glass @ui: sidebar_icon="cup"
	Glass() Glass
	// RecipeStep @ui: sidebar_icon="list-ol"
	RecipeStep() RecipeStep
	// RecipeType @ui: sidebar_icon="journal-bookmark"
	RecipeType() RecipeType
	// TabSummary @ui: sidebar_icon="receipt-cutoff"
	TabSummary() TabSummary
}

type ServiceTable interface {
	// ServiceTableID @ui: column_name="ID"
	ServiceTableID() ServiceTableID
	// Name @ui: column_name="Table", ordinal=0
	Name() Name
	Capacity() Capacity
	Active() Active
	// LastUpdate @ui: column_format="timestamp_ms", ordinal=-1
	LastUpdate() LastUpdate
	Tabs(target Tab, via Tab) []Tab
}

type Tab interface {
	// TabID @ui: column_name="ID"
	TabID() TabID
	ServiceTableID() ServiceTableID
	ShiftID() ShiftID
	GuestCount() GuestCount
	Active() Active
	// OpenedAt @ui: column_format="timestamp_ms"
	OpenedAt() OpenedAt
	// LastUpdate @ui: column_format="timestamp_ms", ordinal=-1
	LastUpdate() LastUpdate
	ServiceTable(target ServiceTable) ServiceTable
	Shift(target Shift) Shift
	Items(target TabItem, via TabItem) []TabItem
	Payments(target Payment, via Payment) []Payment
}

// TabSummary @xyz: storage="service"
// TabSummary is a Tab with its running totals. It has no table: its rows are the request's Tab rows, and
// the totals are expressions over the tab's items, computed the first time one is read. Void items
// (item status 5, data/item_status.tsv) do not count; delivered ones (4) are no longer open.
type TabSummary interface {
	Tab
	// ItemCount @ui: column_name="Items"
	// ItemCount @xyz: expr="sum(filter(Items, .ItemStatusID != 5), .Quantity)"
	ItemCount() Quantity
	// OpenCount @ui: column_name="Open"
	// OpenCount @xyz: expr="sum(filter(Items, .ItemStatusID != 5 and .ItemStatusID != 4), .Quantity)"
	OpenCount() Quantity
	// Total @ui: column_format="currency"
	// Total @xyz: expr="sum(filter(Items, .ItemStatusID != 5), .Quantity * (.MenuItem.Ticket.Price + sum(.Modifiers, .Quantity * .PriceAdjustment)))"
	Total() Price
	// PaidAmount @ui: column_format="currency"
	// PaidAmount @xyz: expr="sum(filter(Payments, .PaymentStatus == 'settled'), .Amount)"
	PaidAmount() Price
	// TipTotal @ui: column_format="currency"
	// TipTotal @xyz: expr="sum(filter(Payments, .PaymentStatus == 'settled'), .TipAmount)"
	TipTotal() Price
	// BalanceDue @ui: column_format="currency"
	// BalanceDue @xyz: expr="sum(filter(Items, .ItemStatusID != 5), .Quantity * (.MenuItem.Ticket.Price + sum(.Modifiers, .Quantity * .PriceAdjustment))) - sum(filter(Payments, .PaymentStatus == 'settled'), .Amount)"
	BalanceDue() Price
}

type TabItem interface {
	// TabItemID @ui: column_name="ID"
	TabItemID() TabItemID
	TabID() TabID
	MenuItemID() MenuItemID
	Quantity() Quantity
	Notes() Notes
	ItemStatusID() ItemStatusID
	// CreatedAt @ui: column_format="timestamp_ms"
	CreatedAt() CreatedAt
	// LastUpdate @ui: column_format="timestamp_ms", ordinal=-1
	LastUpdate() LastUpdate
	Tab(target Tab) Tab
	MenuItem(target MenuItem) MenuItem
	ItemStatus(target ItemStatus) ItemStatus
	Modifiers(target TabItemModifier, via TabItemModifier) []TabItemModifier
}

// ItemStatus @xyz: mesh="shared"
type ItemStatus interface {
	// ItemStatusID @ui: column_name="ID"
	ItemStatusID() ItemStatusID
	// Name @ui: column_name="Status", ordinal=0
	Name() Name
	// LastUpdate @ui: column_format="timestamp_ms", ordinal=-1
	LastUpdate() LastUpdate
}

// MenuCategory @xyz: mesh="shared"
type MenuCategory interface {
	// MenuCategoryID @ui: column_name="ID"
	MenuCategoryID() MenuCategoryID
	RecipeTypeID() *RecipeTypeID
	// Name @ui: column_name="Category", ordinal=0
	Name() Name
	SortOrder() SortOrder
	// LastUpdate @ui: column_format="timestamp_ms", ordinal=-1
	LastUpdate() LastUpdate
}

// MenuItem @xyz: mesh="shared"
type MenuItem interface {
	// MenuItemID @ui: column_name="ID"
	MenuItemID() MenuItemID
	// Name @ui: column_name="Name", ordinal=0
	Name() Name
	// RecipeTypeID @ui: column_name="Type"
	RecipeTypeID() RecipeTypeID
	MenuCategoryID() MenuCategoryID
	TicketID() TicketID
	// TechniqueID @ui: column_name="Method"
	TechniqueID() TechniqueID
	// GlassID @ui: column_name="Glass"
	GlassID() GlassID
	Garnish() Garnish
	// Servings @ui: column_name="Serves"
	Servings() Servings
	// PrepMinutes @ui: column_name="Prep (min)"
	PrepMinutes() Minutes
	// CookMinutes @ui: column_name="Cook (min)"
	CookMinutes() Minutes
	Source() Source
	PhotoName() PhotoName
	SortOrder() SortOrder
	// Active @ui: column_name="Published"
	Active() Active
	// CreatedAt @ui: column_format="timestamp_ms"
	CreatedAt() CreatedAt
	// LastUpdate @ui: column_format="timestamp_ms", ordinal=-1
	LastUpdate() LastUpdate
	RecipeType(target RecipeType) RecipeType
	MenuCategory(target MenuCategory) MenuCategory
	Ticket(target Ticket) Ticket
	Technique(target Technique) Technique
	Glass(target Glass) Glass
	// Lines are the ordered ingredient lines; each links to the Ingredient catalog.
	Lines(target MenuItemIngredient, via MenuItemIngredient) []MenuItemIngredient
	Steps(target RecipeStep, via RecipeStep) []RecipeStep
	Venues(target Venue, via MenuItemVenue) []Venue
	Modifiers(target Modifier, via MenuItemModifier) []Modifier
}

type MenuItemAvailability interface {
	// MenuItemAvailabilityID @ui: column_name="ID"
	MenuItemAvailabilityID() MenuItemAvailabilityID
	VenueID() VenueID
	MenuItemID() MenuItemID
	Available() Active
	Reason() Notes
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Venue(target Venue) Venue
	MenuItem(target MenuItem) MenuItem
}

// Modifier @xyz: mesh="shared"
type Modifier interface {
	// ModifierID @ui: column_name="ID"
	ModifierID() ModifierID
	// Name @ui: column_name="Modifier", ordinal=0
	Name() Name
	GroupName() Name
	PriceAdjustment() PriceAdjustment
	Active() Active
	SortOrder() SortOrder
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
}

// MenuItemModifier @xyz: mesh="shared"
type MenuItemModifier interface {
	// MenuItemModifierID @ui: column_name="ID"
	MenuItemModifierID() MenuItemModifierID
	MenuItemID() MenuItemID
	ModifierID() ModifierID
	SortOrder() SortOrder
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	MenuItem(target MenuItem) MenuItem
	Modifier(target Modifier) Modifier
}

type TabItemModifier interface {
	// TabItemModifierID @ui: column_name="ID"
	TabItemModifierID() TabItemModifierID
	TabItemID() TabItemID
	ModifierID() ModifierID
	Quantity() Quantity
	PriceAdjustment() PriceAdjustment
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	TabItem(target TabItem) TabItem
	Modifier(target Modifier) Modifier
}

// MenuItemCard @xyz: projection="MenuItem"
// MenuItemCard is the recipe card: what the recipe page and the menu panel show of a MenuItem, and the
// pruned JSON the edge client reads (/api/type/menu_item_card). It reads through MenuItem.
type MenuItemCard interface {
	MenuItemID() MenuItemID
	Name() Name
	Active() Active
	Garnish() Garnish
	Servings() Servings
	PrepMinutes() Minutes
	CookMinutes() Minutes
	Source() Source
	PhotoName() PhotoName
	RecipeType(target RecipeType) RecipeType
	Technique(target Technique) Technique
	Glass(target Glass) Glass
	Lines(target MenuItemIngredient, via MenuItemIngredient) []MenuItemIngredient
	Steps(target RecipeStep, via RecipeStep) []RecipeStep
	Modifiers(target Modifier, via MenuItemModifier) []Modifier
}

// MenuItemIngredient stores each ingredient line for a menu item in display order.
// Description holds the full recipe line (quantity + ingredient text).
// IngredientID links to the Ingredient catalog for inventory tracking (0 = not tracked).
// MenuItemIngredient @xyz: mesh="shared"
type MenuItemIngredient interface {
	// MenuItemIngredientID @ui: column_name="ID"
	MenuItemIngredientID() MenuItemIngredientID
	MenuItemID() MenuItemID
	IngredientID() IngredientID
	SortOrder() SortOrder
	// Description @ui: column_name="Ingredient"
	Description() Description
	// LastUpdate @ui: column_format="timestamp_ms", ordinal=-1
	LastUpdate() LastUpdate
	MenuItem(target MenuItem) MenuItem
	Ingredient(target Ingredient) Ingredient
}

// Ingredient @xyz: mesh="shared"
type Ingredient interface {
	// IngredientID @ui: column_name="ID"
	IngredientID() IngredientID
	// Name @ui: column_name="Ingredient", ordinal=0
	Name() Name
	Unit() Unit
	// LastUpdate @ui: column_format="timestamp_ms", ordinal=-1
	LastUpdate() LastUpdate
}

type IngredientStock interface {
	// IngredientStockID @ui: column_name="ID"
	IngredientStockID() IngredientStockID
	IngredientID() IngredientID
	Quantity() Quantity
	// ParLevel @ui: column_name="Par Level"
	ParLevel() Quantity
	// LastUpdate @ui: column_format="timestamp_ms", ordinal=-1
	LastUpdate() LastUpdate
	Ingredient(target Ingredient) Ingredient
}

// Ticket @xyz: mesh="shared"
type Ticket interface {
	// TicketID @ui: column_name="ID"
	TicketID() TicketID
	RecipeTypeID() *RecipeTypeID
	// Name @ui: column_name="Price tier", ordinal=0
	Name() Name
	// Price @ui: column_format="currency"
	Price() Price
	// LastUpdate @ui: column_format="timestamp_ms", ordinal=-1
	LastUpdate() LastUpdate
}

// Technique @xyz: mesh="shared"
type Technique interface {
	// TechniqueID @ui: column_name="ID"
	TechniqueID() TechniqueID
	RecipeTypeID() *RecipeTypeID
	// Name @ui: column_name="Technique", ordinal=0
	Name() Name
	// LastUpdate @ui: column_format="timestamp_ms", ordinal=-1
	LastUpdate() LastUpdate
}

// Venue is a bar/outlet that pours drinks (e.g. Batson River, Lobby Bar).
// Venues become the top-level tabs of the bar menu, ordered by SortOrder.
// Venue @xyz: mesh="shared"
type Venue interface {
	// VenueID @ui: column_name="ID"
	VenueID() VenueID
	// Name @ui: column_name="Venue", ordinal=0
	Name() Name
	SortOrder() SortOrder
	// LastUpdate @ui: column_format="timestamp_ms", ordinal=-1
	LastUpdate() LastUpdate
	MenuItems(target MenuItem, via MenuItemVenue) []MenuItem
}

// MenuItemVenue is the many-to-many join between MenuItem and Venue.
// MenuItemVenue @xyz: mesh="shared"
type MenuItemVenue interface {
	// MenuItemVenueID @ui: column_name="ID"
	MenuItemVenueID() MenuItemVenueID
	MenuItemID() MenuItemID
	VenueID() VenueID
	// LastUpdate @ui: column_format="timestamp_ms", ordinal=-1
	LastUpdate() LastUpdate
	MenuItem(target MenuItem) MenuItem
	Venue(target Venue) Venue
}

// Glass @xyz: mesh="shared"
type Glass interface {
	// GlassID @ui: column_name="ID"
	GlassID() GlassID
	// Name @ui: column_name="Glass", ordinal=0
	Name() Name
	// LastUpdate @ui: column_format="timestamp_ms", ordinal=-1
	LastUpdate() LastUpdate
}

// RecipeType distinguishes drink recipes (bar) from food recipes (kitchen).
// Both share the Ingredient catalog, so a lemon is one ingredient used by either.
// RecipeType @xyz: mesh="shared"
type RecipeType interface {
	// RecipeTypeID @ui: column_name="ID"
	RecipeTypeID() RecipeTypeID
	// Name @ui: column_name="Type", ordinal=0
	Name() Name
	SortOrder() SortOrder
	// LastUpdate @ui: column_format="timestamp_ms", ordinal=-1
	LastUpdate() LastUpdate
}

// RecipeStep is an ordered preparation instruction for a menu item
// (rendered after the ingredient lines).
// RecipeStep @xyz: mesh="shared"
type RecipeStep interface {
	// RecipeStepID @ui: column_name="ID"
	RecipeStepID() RecipeStepID
	MenuItemID() MenuItemID
	SortOrder() SortOrder
	// Description @ui: column_name="Step"
	Description() Description
	// LastUpdate @ui: column_format="timestamp_ms", ordinal=-1
	LastUpdate() LastUpdate
	MenuItem(target MenuItem) MenuItem
}

type Staff interface {
	// StaffID @ui: column_name="ID"
	StaffID() StaffID
	// Name @xyz: private
	Name() Name
	Role() Name
	Active() Active
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
}

type Shift interface {
	// ShiftID @ui: column_name="ID"
	ShiftID() ShiftID
	StaffID() StaffID
	// StartedAt @ui: column_format="timestamp_ms"
	StartedAt() CreatedAt
	// ClosedAt @ui: column_format="timestamp_ms"
	ClosedAt() CreatedAt
	OpeningCash() Price
	ClosingCash() Price
	Active() Active
	Notes() Notes
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Staff(target Staff) Staff
	Tabs(target Tab, via Tab) []Tab
}

type Payment interface {
	// PaymentID @ui: column_name="ID"
	PaymentID() PaymentID
	TabID() TabID
	ShiftID() ShiftID
	Amount() Price
	TipAmount() Price
	PaymentMethod() PaymentMethod
	PaymentStatus() PaymentStatus
	// PaidAt @ui: column_format="timestamp_ms"
	PaidAt() CreatedAt
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Tab(target Tab) Tab
	Shift(target Shift) Shift
}

// ShiftCloseout @xyz: storage="service", rows="ShiftCloseoutRows"
type ShiftCloseout interface {
	// ShiftCloseoutID @ui: column_name="ID"
	ShiftCloseoutID() ShiftCloseoutID
	ShiftID() ShiftID
	StaffID() StaffID
	// BusinessDate @ui: column_format="timestamp_ms"
	BusinessDate() BusinessDate
	NetSales() Price
	Tips() Price
	CashPayments() Price
	CashTips() Price
	OtherPayments() Price
	PaymentCount() Count
	TabCount() Count
	OpeningCash() Price
	ClosingCash() Price
	CashVariance() Price
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Shift(target Shift) Shift
}

// SalesDay @xyz: storage="service", mesh="up", rows="SalesDayRows"
type SalesDay interface {
	// SalesDayID @ui: column_name="ID"
	SalesDayID() SalesDayID
	// BusinessDate @ui: column_format="timestamp_ms"
	BusinessDate() BusinessDate
	NetSales() Price
	TipTotal() Price
	PaymentCount() Count
	TabCount() Count
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
}

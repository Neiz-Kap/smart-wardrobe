// DTOs mirrored from internal/api (Go). Keep in sync with the JSON tags there.

export type ItemState = 'clean' | 'dirty' | 'in_load'
export type ColorGroup = 'white' | 'light' | 'dark' | 'colored'
export type Fabric = 'cotton' | 'linen' | 'wool' | 'silk' | 'viscose' | 'modal' | 'tencel' | 'polyester' | 'acrylic' | 'blend'
export type Category = 'tshirt' | 'polo' | 'shirt' | 'trousers' | 'jeans' | 'sweater' | 'blazer' | 'underwear' | 'socks'
  | 'sport' | 'bedding' | 'towel' | 'shoes' | 'outerwear' | 'dress' | 'other'
export type CareMethod = 'machine' | 'hand' | 'dry_clean' | 'steam_only'
export type WashMode = 'normal' | 'mild' | 'very_mild' | 'hand' | 'do_not_wash'
export type Bleach = 'any' | 'non_chlorine' | 'none'
export type Tumble = 'normal' | 'low' | 'none'
export type NaturalDry = 'line' | 'drip' | 'flat'
export type ProgramMode = 'normal' | 'mild' | 'very_mild' | 'wool' | 'hand' | 'sport' | 'quick'
export type Strategy = 'quality' | 'balanced' | 'minimum'
export type LoadStatus = 'created' | 'running' | 'drying' | 'done' | 'cancelled' | 'archived'

export interface CareLabel {
  wash: { max_temp_c: number, mode: WashMode }
  bleach: Bleach
  dry: { tumble: Tumble, natural: NaturalDry, shade: boolean }
  iron_max: number
  professional: { dry_clean_allowed: boolean, wet_clean_allowed: boolean }
}

export interface Member {
  id: number
  display_name: string
}

export interface Me {
  user: Member
  household: { id: number, name: string }
  members: Member[]
}

export interface Invite {
  token: string
  path: string
  expires_at: number
}

export interface Item {
  id: number
  owner_id: number
  name: string
  source_url: string
  photo_url: string
  category: Category
  color: ColorGroup
  fabric: Fabric
  has_print: boolean
  bleeds: boolean
  wears_before_wash: number
  wear_count: number
  state: ItemState
  care_method: CareMethod
  weight_g: number
  care_label: CareLabel
  load_id: number | null
}

export interface ItemInput {
  name: string
  owner_id?: number
  source_url?: string
  category: Category
  color: ColorGroup
  fabric: Fabric
  has_print: boolean
  bleeds: boolean
  wears_before_wash?: number
  care_method?: CareMethod
  weight_g?: number
  care_label?: CareLabel
  state?: 'clean' | 'dirty'
}

export interface CategoryDefaults {
  category: Category
  name_ru: string
  weight_g: number
  wears_before_wash: number
  care_method: CareMethod
  care_label: CareLabel
}

export interface Catalog {
  categories: CategoryDefaults[]
  fabrics: Fabric[]
  colors: ColorGroup[]
  care_methods: CareMethod[]
  fabric_defaults: Record<Category, Record<Fabric, CareLabel>>
}

export interface Program {
  id: number
  name: string
  max_temp_c: number
  max_spin: number
  mode: ProgramMode
  has_prewash: boolean
}

export type ProgramInput = Omit<Program, 'id'>

export interface Machine {
  id: number
  name: string
  capacity_kg: number
  is_hand_wash: boolean
  programs: Program[]
}

export interface MachineInput {
  name: string
  capacity_kg: number
  programs: ProgramInput[]
}

export interface Drying {
  tumble: Tumble
  natural: NaturalDry
  shade: boolean
  steps: string[]
}

export interface Load {
  id: number
  position: number
  status: LoadStatus
  cancelled: boolean
  strategy: Strategy
  heavy_soil: boolean
  machine_id: number | null
  machine_name: string
  program: Program | null
  temp_c: number
  mode: WashMode
  spin_rpm: number
  hand_wash: boolean
  color: ColorGroup
  bleeds: boolean
  weight_g: number
  capacity_g: number
  care_label: CareLabel
  detergent: string[]
  pre_treatment: string[]
  drying: Drying
  hand_steps: string[]
  warnings: string[]
  rationale: string
  limiting_item_id: number
  items: Item[]
  created_at: string
  updated_at: string
}

export interface NotWashable {
  item_id: number
  name: string
  recommendation: string
}

export interface PlanResult {
  loads: Load[]
  not_washable: NotWashable[]
}

export interface PlanRequest {
  item_ids: number[]
  machine_id: number
  strategy: Strategy
  heavy_soil: boolean
}

export interface MoveResult {
  loads: Load[]
  deleted_load_id: number | null
  conflicts: string[]
}

export interface ItemFilters {
  owner?: number | null
  state?: ItemState | null
}

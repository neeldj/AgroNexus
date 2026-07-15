export interface FieldData {
  id: string;
  farmer_id: string;
  farmer_name: string;
  crop_type: string;
  area_acres: number;
  survey_number: string;
  coordinates: [number, number][];
  village: string;
  district: string;
  state: string;
}

export interface FieldsResponse {
  fields: FieldData[];
  total: number;
}
package schemata

import (
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func CloudServicesSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"a_c_m": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"a_k_s_m_a_n_a_g_e_d_c_l_u_s_t_e_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"a_l_a_r_m_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"a_n_a_l_y_s_i_s_s_e_r_v_i_c_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"api_g_a_t_e_w_a_y": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"api_g_a_t_e_w_a_y_v2": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"api_m_a_n_a_g_e_m_e_n_t": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"a_p_p_e_n_g_i_n_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"a_p_p_l_i_c_a_t_i_o_n_e_l_b": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"a_p_p_l_i_c_a_t_i_o_n_g_a_t_e_w_a_y": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"a_p_p_l_i_c_a_t_i_o_n_i_n_s_i_g_h_t_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"a_p_p_l_i_c_a_t_i_o_n_m_i_g_r_a_t_i_o_n_s_e_r_v_i_c_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"a_p_p_s_e_r_v_i_c_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"a_p_p_s_e_r_v_i_c_e_e_n_v_i_r_o_n_m_e_n_t": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"a_p_p_s_e_r_v_i_c_e_p_l_a_n": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"a_p_p_s_t_r_e_a_m": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"a_t_h_e_n_a": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"a_u_t_o_m_a_t_i_o_n_a_c_c_o_u_n_t": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"a_u_t_o_s_c_a_l_i_n_g": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"b_a_c_k_u_p": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"b_a_c_k_u_p_p_r_o_t_e_c_t_e_d_i_t_e_m_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"b_a_c_k_u_p_p_r_o_t_e_c_t_e_d_r_e_s_o_u_r_c_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"b_a_t_c_h_a_c_c_o_u_n_t": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"b_e_d_r_o_c_k": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"b_l_o_b_s_t_o_r_a_g_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"b_o_t_s_e_r_v_i_c_e_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_d_n_p_r_o_f_i_l_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_a_ip_l_a_t_f_o_r_m": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_b_i_g_t_a_b_l_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_c_o_m_p_o_s_e_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_d_a_t_a_f_l_o_w": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_d_a_t_a_p_r_o_c": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_d_l_p": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_dns": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_f_i_l_e_s_t_o_r_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_f_i_r_e_s_t_o_r_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_f_r_o_n_t": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_f_u_n_c_t_i_o_n": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_i_n_t_e_r_c_o_n_n_e_c_t": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_i_o_t": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_udp_u_b_s_u_b": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_r_e_d_i_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_r_o_u_t_e_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_r_u_n": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_s_e_a_r_c_h": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_s_p_a_n_n_e_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_sql": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_s_t_o_r_a_g_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_t_a_s_k_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_t_p_u": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_l_o_u_d_t_r_a_c_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_o_d_e_b_ui_l_d": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_o_g_n_i_t_i_v_e_s_e_a_r_c_h": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_o_g_n_i_t_i_v_e_s_e_r_v_i_c_e_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_o_g_n_i_t_o": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_o_m_p_u_t_e_e_n_g_i_n_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_o_m_p_u_t_e_e_n_g_i_n_e_a_u_t_o_s_c_a_l_e_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_o_n_t_a_i_n_e_r_a_p_p_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_o_n_t_a_i_n_e_r_i_n_s_t_a_n_c_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_o_n_t_a_i_n_e_r_r_e_g_i_s_t_r_y": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"c_o_s_m_o_s_d_b": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"d_a_t_a_b_r_i_c_k_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"d_a_t_a_f_a_c_t_o_r_y": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"d_a_t_a_l_a_k_e_a_n_a_l_y_t_i_c_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"d_a_t_a_l_a_k_e_s_t_o_r_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"d_b_c_l_u_s_t_e_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"d_i_r_e_c_t_c_o_n_n_e_c_t": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"d_i_r_e_c_t_c_o_n_n_e_c_t_v_i_r_t_u_a_l_i_n_t_e_r_f_a_c_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"d_i_s_k_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"d_m_s_r_e_p_l_i_c_a_t_i_o_n": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"d_m_s_r_e_p_l_i_c_a_t_i_o_n_t_a_s_k_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"d_o_c_d_b": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"d_y_n_a_m_o_d_b": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"e_b_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"e_c2": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"e_c_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"e_c_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"e_f_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"e_k_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"e_l_a_s_t_i_c_a_c_h_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"e_l_a_s_t_i_c_b_e_a_n_s_t_a_l_k": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"e_l_a_s_t_i_c_s_e_a_r_c_h": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"e_l_a_s_t_i_c_t_r_a_n_s_c_o_d_e_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"e_l_b": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"e_m_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"e_v_e_n_t_b_r_id_g_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"e_v_e_n_t_g_r_id": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"e_v_e_n_t_h_u_b": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"e_x_p_r_e_s_s_r_o_u_t_e_c_i_r_c_ui_t": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"f_i_l_e_s_t_o_r_a_g_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"f_i_r_e_h_o_s_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"f_i_r_e_w_a_l_l": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"f_r_o_n_t_d_o_o_r_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"f_s_x": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"f_u_n_c_t_i_o_n": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"g_a_t_e_w_a_y_e_l_b": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"g_l_o_b_a_l_n_e_t_w_o_r_k_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"g_l_u_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"h_d_i_n_s_i_g_h_t": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"https_l_o_a_d_b_a_l_a_n_c_e_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"i_n_t_e_r_c_o_n_n_e_c_t_a_t_t_a_c_h_m_e_n_t": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"i_o_t_h_u_b": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"k_e_y_v_a_u_l_t": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"k_i_n_e_s_i_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"k_i_n_e_s_i_s_v_id_e_o": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"l_a_m_b_d_a": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"l_o_a_d_b_a_l_a_n_c_e_r_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"l_o_g_a_n_a_l_y_t_i_c_s_w_o_r_k_s_p_a_c_e_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"l_o_g_i_c_a_p_p_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"m_a_n_a_g_e_d_s_e_r_v_i_c_e_f_o_r_m_i_c_r_o_s_o_f_t_a_d": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"m_a_r_i_a_d_b": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"m_e_d_i_a_c_o_n_n_e_c_t": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"m_e_d_i_a_c_o_n_v_e_r_t": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"m_e_d_i_a_p_a_c_k_a_g_e_l_i_v_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"m_e_d_i_a_p_a_c_k_a_g_e_v_o_d": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"m_e_d_i_a_s_t_o_r_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"m_e_d_i_a_t_a_i_l_o_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"m_l_w_o_r_k_s_p_a_c_e_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"m_q": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"m_s_k_b_r_o_k_e_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"m_s_k_c_l_u_s_t_e_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"m_y_sql": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"m_y_sql_f_l_e_x_i_b_l_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"n_a_t_g_a_t_e_w_a_y": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"n_a_t_g_a_t_e_w_a_y_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"n_e_t_a_p_p_p_o_o_l_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"n_e_t_w_o_r_k_e_l_b": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"n_e_t_w_o_r_k_i_n_t_e_r_f_a_c_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"n_e_t_w_o_r_k_l_o_a_d_b_a_l_a_n_c_e_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"n_o_t_i_f_i_c_a_t_i_o_n_h_u_b_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"o_c_i_a_u_t_o_n_o_m_o_u_s_d_a_t_a_b_a_s_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"o_c_i_b_l_o_c_k_s_t_o_r_a_g_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"o_c_i_c_o_m_p_u_t_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"o_c_id_y_n_a_m_i_c_r_o_u_t_i_n_g_g_a_t_e_w_a_y": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"o_c_i_f_u_n_c_t_i_o_n_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"o_c_i_o_b_j_e_c_t_s_t_o_r_a_g_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"o_c_i_s_i_t_e_t_o_s_i_t_e_v_p_n": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"o_p_e_n_a_i_s_e_r_v_i_c_e_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"o_p_s_w_o_r_k_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"p_o_s_t_g_r_e_sql": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"p_o_s_t_g_r_e_sql_c_i_t_u_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"p_o_s_t_g_r_e_sql_f_l_e_x_i_b_l_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"p_o_w_e_r_b_i_e_m_b_e_d_d_e_d": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"p_r_i_v_a_t_e_l_i_n_k_e_n_d_p_o_i_n_t_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"p_r_i_v_a_t_e_l_i_n_k_s_e_r_v_i_c_e_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"p_u_b_l_i_c_ip": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"q_b_u_s_i_n_e_s_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"q_u_e_u_e_s_t_o_r_a_g_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"q_ui_c_k_s_i_g_h_t_d_a_s_h_b_o_a_r_d_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"q_ui_c_k_s_i_g_h_t_d_a_t_a_s_e_t_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"r_d_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"r_e_c_o_v_e_r_y_p_r_o_t_e_c_t_e_d_i_t_e_m_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"r_e_c_o_v_e_r_y_s_e_r_v_i_c_e_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"r_e_d_i_s_c_a_c_h_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"r_e_d_i_s_c_a_c_h_e_e_n_t_e_r_p_r_i_s_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"r_e_d_s_h_i_f_t": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"r_e_d_s_h_i_f_t_s_e_r_v_e_r_l_e_s_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"r_e_g_i_o_n_a_l_https_l_o_a_d_b_a_l_a_n_c_e_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"r_e_g_i_o_n_a_l_n_e_t_w_o_r_k_l_o_a_d_b_a_l_a_n_c_e_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"r_e_l_a_y_n_a_m_e_s_p_a_c_e_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"r_o_u_t_e53": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"r_o_u_t_e53_h_o_s_t_e_d_z_o_n_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"r_o_u_t_e53_r_e_s_o_l_v_e_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"s3": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"s_a_g_e_m_a_k_e_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"s_e_r_v_i_c_e_b_u_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"s_e_r_v_i_c_e_f_a_b_r_i_c_m_e_s_h": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"s_e_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"s_i_g_n_a_l_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"s_n_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"sql_d_a_t_a_b_a_s_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"sql_e_l_a_s_t_i_c_p_o_o_l": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"sql_m_a_n_a_g_e_d_i_n_s_t_a_n_c_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"s_q_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"s_t_e_p_f_u_n_c_t_i_o_n_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"s_t_o_r_a_g_e_a_c_c_o_u_n_t": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"s_t_r_e_a_m_a_n_a_l_y_t_i_c_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"s_w_f_a_c_t_i_v_i_t_y": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"s_w_f_w_o_r_k_f_l_o_w": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"s_y_n_a_p_s_e_w_o_r_k_s_p_a_c_e_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"t_a_b_l_e_s_t_o_r_a_g_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"t_r_a_f_f_i_c_m_a_n_a_g_e_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"t_r_a_n_s_f_e_r": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"t_r_a_n_s_i_t_g_a_t_e_w_a_y": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"t_r_a_n_s_i_t_g_a_t_e_w_a_y_a_t_t_a_c_h_m_e_n_t": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"v_i_r_t_u_a_l_d_e_s_k_t_o_p": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"v_i_r_t_u_a_l_h_u_b_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"v_i_r_t_u_a_l_m_a_c_h_i_n_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"v_i_r_t_u_a_l_m_a_c_h_i_n_e_s_c_a_l_e_s_e_t": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"v_i_r_t_u_a_l_m_a_c_h_i_n_e_s_c_a_l_e_s_e_t_vm": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"v_i_r_t_u_a_l_n_e_t_w_o_r_k_g_a_t_e_w_a_y": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"v_i_r_t_u_a_l_n_e_t_w_o_r_k_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"v_p_n": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"v_p_n_g_a_t_e_w_a_y": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"v_p_n_g_a_t_e_w_a_y_s": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"v_p_n_h_a_g_a_t_e_w_a_y": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"w_o_r_k_s_p_a_c_e": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
		"w_o_r_k_s_p_a_c_e_d_i_r_e_c_t_o_r_y": {
			Type: schema.TypeList, //GoType: CloudServiceSettings
			Elem: &schema.Resource{
				Schema: CloudServiceSettingsSchema(),
			},
			Optional: true,
		},
		
	}
}

func SetCloudServicesSubResourceData(m []*models.CloudServices) (d []*map[string]interface{}) {
	for _, cloudServices := range m {
		if cloudServices != nil {
			properties := make(map[string]interface{})
			properties["a_c_m"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.ACM})
			properties["a_k_s_m_a_n_a_g_e_d_c_l_u_s_t_e_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.AKSMANAGEDCLUSTER})
			properties["a_l_a_r_m_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.ALARMS})
			properties["a_n_a_l_y_s_i_s_s_e_r_v_i_c_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.ANALYSISSERVICE})
			properties["api_g_a_t_e_w_a_y"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.APIGATEWAY})
			properties["api_g_a_t_e_w_a_y_v2"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.APIGATEWAYV2})
			properties["api_m_a_n_a_g_e_m_e_n_t"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.APIMANAGEMENT})
			properties["a_p_p_e_n_g_i_n_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.APPENGINE})
			properties["a_p_p_l_i_c_a_t_i_o_n_e_l_b"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.APPLICATIONELB})
			properties["a_p_p_l_i_c_a_t_i_o_n_g_a_t_e_w_a_y"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.APPLICATIONGATEWAY})
			properties["a_p_p_l_i_c_a_t_i_o_n_i_n_s_i_g_h_t_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.APPLICATIONINSIGHTS})
			properties["a_p_p_l_i_c_a_t_i_o_n_m_i_g_r_a_t_i_o_n_s_e_r_v_i_c_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.APPLICATIONMIGRATIONSERVICE})
			properties["a_p_p_s_e_r_v_i_c_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.APPSERVICE})
			properties["a_p_p_s_e_r_v_i_c_e_e_n_v_i_r_o_n_m_e_n_t"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.APPSERVICEENVIRONMENT})
			properties["a_p_p_s_e_r_v_i_c_e_p_l_a_n"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.APPSERVICEPLAN})
			properties["a_p_p_s_t_r_e_a_m"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.APPSTREAM})
			properties["a_t_h_e_n_a"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.ATHENA})
			properties["a_u_t_o_m_a_t_i_o_n_a_c_c_o_u_n_t"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.AUTOMATIONACCOUNT})
			properties["a_u_t_o_s_c_a_l_i_n_g"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.AUTOSCALING})
			properties["b_a_c_k_u_p"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.BACKUP})
			properties["b_a_c_k_u_p_p_r_o_t_e_c_t_e_d_i_t_e_m_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.BACKUPPROTECTEDITEMS})
			properties["b_a_c_k_u_p_p_r_o_t_e_c_t_e_d_r_e_s_o_u_r_c_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.BACKUPPROTECTEDRESOURCE})
			properties["b_a_t_c_h_a_c_c_o_u_n_t"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.BATCHACCOUNT})
			properties["b_e_d_r_o_c_k"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.BEDROCK})
			properties["b_l_o_b_s_t_o_r_a_g_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.BLOBSTORAGE})
			properties["b_o_t_s_e_r_v_i_c_e_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.BOTSERVICES})
			properties["c_d_n_p_r_o_f_i_l_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CDNPROFILE})
			properties["c_l_o_u_d_a_ip_l_a_t_f_o_r_m"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDAIPLATFORM})
			properties["c_l_o_u_d_b_i_g_t_a_b_l_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDBIGTABLE})
			properties["c_l_o_u_d_c_o_m_p_o_s_e_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDCOMPOSER})
			properties["c_l_o_u_d_d_a_t_a_f_l_o_w"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDDATAFLOW})
			properties["c_l_o_u_d_d_a_t_a_p_r_o_c"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDDATAPROC})
			properties["c_l_o_u_d_d_l_p"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDDLP})
			properties["c_l_o_u_d_dns"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDDNS})
			properties["c_l_o_u_d_f_i_l_e_s_t_o_r_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDFILESTORE})
			properties["c_l_o_u_d_f_i_r_e_s_t_o_r_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDFIRESTORE})
			properties["c_l_o_u_d_f_r_o_n_t"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDFRONT})
			properties["c_l_o_u_d_f_u_n_c_t_i_o_n"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDFUNCTION})
			properties["c_l_o_u_d_i_n_t_e_r_c_o_n_n_e_c_t"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDINTERCONNECT})
			properties["c_l_o_u_d_i_o_t"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDIOT})
			properties["c_l_o_udp_u_b_s_u_b"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDPUBSUB})
			properties["c_l_o_u_d_r_e_d_i_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDREDIS})
			properties["c_l_o_u_d_r_o_u_t_e_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDROUTER})
			properties["c_l_o_u_d_r_u_n"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDRUN})
			properties["c_l_o_u_d_s_e_a_r_c_h"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDSEARCH})
			properties["c_l_o_u_d_s_p_a_n_n_e_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDSPANNER})
			properties["c_l_o_u_d_sql"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDSQL})
			properties["c_l_o_u_d_s_t_o_r_a_g_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDSTORAGE})
			properties["c_l_o_u_d_t_a_s_k_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDTASKS})
			properties["c_l_o_u_d_t_p_u"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDTPU})
			properties["c_l_o_u_d_t_r_a_c_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CLOUDTRACE})
			properties["c_o_d_e_b_ui_l_d"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CODEBUILD})
			properties["c_o_g_n_i_t_i_v_e_s_e_a_r_c_h"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.COGNITIVESEARCH})
			properties["c_o_g_n_i_t_i_v_e_s_e_r_v_i_c_e_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.COGNITIVESERVICES})
			properties["c_o_g_n_i_t_o"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.COGNITO})
			properties["c_o_m_p_u_t_e_e_n_g_i_n_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.COMPUTEENGINE})
			properties["c_o_m_p_u_t_e_e_n_g_i_n_e_a_u_t_o_s_c_a_l_e_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.COMPUTEENGINEAUTOSCALER})
			properties["c_o_n_t_a_i_n_e_r_a_p_p_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CONTAINERAPPS})
			properties["c_o_n_t_a_i_n_e_r_i_n_s_t_a_n_c_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CONTAINERINSTANCE})
			properties["c_o_n_t_a_i_n_e_r_r_e_g_i_s_t_r_y"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.CONTAINERREGISTRY})
			properties["c_o_s_m_o_s_d_b"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.COSMOSDB})
			properties["d_a_t_a_b_r_i_c_k_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.DATABRICKS})
			properties["d_a_t_a_f_a_c_t_o_r_y"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.DATAFACTORY})
			properties["d_a_t_a_l_a_k_e_a_n_a_l_y_t_i_c_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.DATALAKEANALYTICS})
			properties["d_a_t_a_l_a_k_e_s_t_o_r_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.DATALAKESTORE})
			properties["d_b_c_l_u_s_t_e_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.DBCLUSTER})
			properties["d_i_r_e_c_t_c_o_n_n_e_c_t"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.DIRECTCONNECT})
			properties["d_i_r_e_c_t_c_o_n_n_e_c_t_v_i_r_t_u_a_l_i_n_t_e_r_f_a_c_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.DIRECTCONNECTVIRTUALINTERFACE})
			properties["d_i_s_k_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.DISKS})
			properties["d_m_s_r_e_p_l_i_c_a_t_i_o_n"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.DMSREPLICATION})
			properties["d_m_s_r_e_p_l_i_c_a_t_i_o_n_t_a_s_k_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.DMSREPLICATIONTASKS})
			properties["d_o_c_d_b"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.DOCDB})
			properties["d_y_n_a_m_o_d_b"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.DYNAMODB})
			properties["e_b_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.EBS})
			properties["e_c2"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.EC2})
			properties["e_c_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.ECR})
			properties["e_c_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.ECS})
			properties["e_f_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.EFS})
			properties["e_k_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.EKS})
			properties["e_l_a_s_t_i_c_a_c_h_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.ELASTICACHE})
			properties["e_l_a_s_t_i_c_b_e_a_n_s_t_a_l_k"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.ELASTICBEANSTALK})
			properties["e_l_a_s_t_i_c_s_e_a_r_c_h"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.ELASTICSEARCH})
			properties["e_l_a_s_t_i_c_t_r_a_n_s_c_o_d_e_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.ELASTICTRANSCODER})
			properties["e_l_b"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.ELB})
			properties["e_m_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.EMR})
			properties["e_v_e_n_t_b_r_id_g_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.EVENTBRIDGE})
			properties["e_v_e_n_t_g_r_id"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.EVENTGRID})
			properties["e_v_e_n_t_h_u_b"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.EVENTHUB})
			properties["e_x_p_r_e_s_s_r_o_u_t_e_c_i_r_c_ui_t"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.EXPRESSROUTECIRCUIT})
			properties["f_i_l_e_s_t_o_r_a_g_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.FILESTORAGE})
			properties["f_i_r_e_h_o_s_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.FIREHOSE})
			properties["f_i_r_e_w_a_l_l"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.FIREWALL})
			properties["f_r_o_n_t_d_o_o_r_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.FRONTDOORS})
			properties["f_s_x"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.FSX})
			properties["f_u_n_c_t_i_o_n"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.FUNCTION})
			properties["g_a_t_e_w_a_y_e_l_b"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.GATEWAYELB})
			properties["g_l_o_b_a_l_n_e_t_w_o_r_k_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.GLOBALNETWORKS})
			properties["g_l_u_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.GLUE})
			properties["h_d_i_n_s_i_g_h_t"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.HDINSIGHT})
			properties["https_l_o_a_d_b_a_l_a_n_c_e_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.HTTPSLOADBALANCER})
			properties["i_n_t_e_r_c_o_n_n_e_c_t_a_t_t_a_c_h_m_e_n_t"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.INTERCONNECTATTACHMENT})
			properties["i_o_t_h_u_b"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.IOTHUB})
			properties["k_e_y_v_a_u_l_t"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.KEYVAULT})
			properties["k_i_n_e_s_i_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.KINESIS})
			properties["k_i_n_e_s_i_s_v_id_e_o"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.KINESISVIDEO})
			properties["l_a_m_b_d_a"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.LAMBDA})
			properties["l_o_a_d_b_a_l_a_n_c_e_r_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.LOADBALANCERS})
			properties["l_o_g_a_n_a_l_y_t_i_c_s_w_o_r_k_s_p_a_c_e_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.LOGANALYTICSWORKSPACES})
			properties["l_o_g_i_c_a_p_p_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.LOGICAPPS})
			properties["m_a_n_a_g_e_d_s_e_r_v_i_c_e_f_o_r_m_i_c_r_o_s_o_f_t_a_d"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.MANAGEDSERVICEFORMICROSOFTAD})
			properties["m_a_r_i_a_d_b"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.MARIADB})
			properties["m_e_d_i_a_c_o_n_n_e_c_t"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.MEDIACONNECT})
			properties["m_e_d_i_a_c_o_n_v_e_r_t"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.MEDIACONVERT})
			properties["m_e_d_i_a_p_a_c_k_a_g_e_l_i_v_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.MEDIAPACKAGELIVE})
			properties["m_e_d_i_a_p_a_c_k_a_g_e_v_o_d"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.MEDIAPACKAGEVOD})
			properties["m_e_d_i_a_s_t_o_r_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.MEDIASTORE})
			properties["m_e_d_i_a_t_a_i_l_o_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.MEDIATAILOR})
			properties["m_l_w_o_r_k_s_p_a_c_e_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.MLWORKSPACES})
			properties["m_q"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.MQ})
			properties["m_s_k_b_r_o_k_e_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.MSKBROKER})
			properties["m_s_k_c_l_u_s_t_e_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.MSKCLUSTER})
			properties["m_y_sql"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.MYSQL})
			properties["m_y_sql_f_l_e_x_i_b_l_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.MYSQLFLEXIBLE})
			properties["n_a_t_g_a_t_e_w_a_y"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.NATGATEWAY})
			properties["n_a_t_g_a_t_e_w_a_y_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.NATGATEWAYS})
			properties["n_e_t_a_p_p_p_o_o_l_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.NETAPPPOOLS})
			properties["n_e_t_w_o_r_k_e_l_b"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.NETWORKELB})
			properties["n_e_t_w_o_r_k_i_n_t_e_r_f_a_c_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.NETWORKINTERFACE})
			properties["n_e_t_w_o_r_k_l_o_a_d_b_a_l_a_n_c_e_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.NETWORKLOADBALANCER})
			properties["n_o_t_i_f_i_c_a_t_i_o_n_h_u_b_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.NOTIFICATIONHUBS})
			properties["o_c_i_a_u_t_o_n_o_m_o_u_s_d_a_t_a_b_a_s_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.OCIAUTONOMOUSDATABASE})
			properties["o_c_i_b_l_o_c_k_s_t_o_r_a_g_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.OCIBLOCKSTORAGE})
			properties["o_c_i_c_o_m_p_u_t_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.OCICOMPUTE})
			properties["o_c_id_y_n_a_m_i_c_r_o_u_t_i_n_g_g_a_t_e_w_a_y"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.OCIDYNAMICROUTINGGATEWAY})
			properties["o_c_i_f_u_n_c_t_i_o_n_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.OCIFUNCTIONS})
			properties["o_c_i_o_b_j_e_c_t_s_t_o_r_a_g_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.OCIOBJECTSTORAGE})
			properties["o_c_i_s_i_t_e_t_o_s_i_t_e_v_p_n"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.OCISITETOSITEVPN})
			properties["o_p_e_n_a_i_s_e_r_v_i_c_e_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.OPENAISERVICES})
			properties["o_p_s_w_o_r_k_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.OPSWORKS})
			properties["p_o_s_t_g_r_e_sql"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.POSTGRESQL})
			properties["p_o_s_t_g_r_e_sql_c_i_t_u_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.POSTGRESQLCITUS})
			properties["p_o_s_t_g_r_e_sql_f_l_e_x_i_b_l_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.POSTGRESQLFLEXIBLE})
			properties["p_o_w_e_r_b_i_e_m_b_e_d_d_e_d"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.POWERBIEMBEDDED})
			properties["p_r_i_v_a_t_e_l_i_n_k_e_n_d_p_o_i_n_t_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.PRIVATELINKENDPOINTS})
			properties["p_r_i_v_a_t_e_l_i_n_k_s_e_r_v_i_c_e_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.PRIVATELINKSERVICES})
			properties["p_u_b_l_i_c_ip"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.PUBLICIP})
			properties["q_b_u_s_i_n_e_s_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.QBUSINESS})
			properties["q_u_e_u_e_s_t_o_r_a_g_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.QUEUESTORAGE})
			properties["q_ui_c_k_s_i_g_h_t_d_a_s_h_b_o_a_r_d_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.QUICKSIGHTDASHBOARDS})
			properties["q_ui_c_k_s_i_g_h_t_d_a_t_a_s_e_t_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.QUICKSIGHTDATASETS})
			properties["r_d_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.RDS})
			properties["r_e_c_o_v_e_r_y_p_r_o_t_e_c_t_e_d_i_t_e_m_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.RECOVERYPROTECTEDITEMS})
			properties["r_e_c_o_v_e_r_y_s_e_r_v_i_c_e_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.RECOVERYSERVICES})
			properties["r_e_d_i_s_c_a_c_h_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.REDISCACHE})
			properties["r_e_d_i_s_c_a_c_h_e_e_n_t_e_r_p_r_i_s_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.REDISCACHEENTERPRISE})
			properties["r_e_d_s_h_i_f_t"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.REDSHIFT})
			properties["r_e_d_s_h_i_f_t_s_e_r_v_e_r_l_e_s_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.REDSHIFTSERVERLESS})
			properties["r_e_g_i_o_n_a_l_https_l_o_a_d_b_a_l_a_n_c_e_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.REGIONALHTTPSLOADBALANCER})
			properties["r_e_g_i_o_n_a_l_n_e_t_w_o_r_k_l_o_a_d_b_a_l_a_n_c_e_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.REGIONALNETWORKLOADBALANCER})
			properties["r_e_l_a_y_n_a_m_e_s_p_a_c_e_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.RELAYNAMESPACES})
			properties["r_o_u_t_e53"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.ROUTE53})
			properties["r_o_u_t_e53_h_o_s_t_e_d_z_o_n_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.ROUTE53HOSTEDZONE})
			properties["r_o_u_t_e53_r_e_s_o_l_v_e_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.ROUTE53RESOLVER})
			properties["s3"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.S3})
			properties["s_a_g_e_m_a_k_e_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.SAGEMAKER})
			properties["s_e_r_v_i_c_e_b_u_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.SERVICEBUS})
			properties["s_e_r_v_i_c_e_f_a_b_r_i_c_m_e_s_h"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.SERVICEFABRICMESH})
			properties["s_e_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.SES})
			properties["s_i_g_n_a_l_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.SIGNALR})
			properties["s_n_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.SNS})
			properties["sql_d_a_t_a_b_a_s_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.SQLDATABASE})
			properties["sql_e_l_a_s_t_i_c_p_o_o_l"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.SQLELASTICPOOL})
			properties["sql_m_a_n_a_g_e_d_i_n_s_t_a_n_c_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.SQLMANAGEDINSTANCE})
			properties["s_q_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.SQS})
			properties["s_t_e_p_f_u_n_c_t_i_o_n_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.STEPFUNCTIONS})
			properties["s_t_o_r_a_g_e_a_c_c_o_u_n_t"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.STORAGEACCOUNT})
			properties["s_t_r_e_a_m_a_n_a_l_y_t_i_c_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.STREAMANALYTICS})
			properties["s_w_f_a_c_t_i_v_i_t_y"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.SWFACTIVITY})
			properties["s_w_f_w_o_r_k_f_l_o_w"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.SWFWORKFLOW})
			properties["s_y_n_a_p_s_e_w_o_r_k_s_p_a_c_e_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.SYNAPSEWORKSPACES})
			properties["t_a_b_l_e_s_t_o_r_a_g_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.TABLESTORAGE})
			properties["t_r_a_f_f_i_c_m_a_n_a_g_e_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.TRAFFICMANAGER})
			properties["t_r_a_n_s_f_e_r"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.TRANSFER})
			properties["t_r_a_n_s_i_t_g_a_t_e_w_a_y"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.TRANSITGATEWAY})
			properties["t_r_a_n_s_i_t_g_a_t_e_w_a_y_a_t_t_a_c_h_m_e_n_t"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.TRANSITGATEWAYATTACHMENT})
			properties["v_i_r_t_u_a_l_d_e_s_k_t_o_p"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.VIRTUALDESKTOP})
			properties["v_i_r_t_u_a_l_h_u_b_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.VIRTUALHUBS})
			properties["v_i_r_t_u_a_l_m_a_c_h_i_n_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.VIRTUALMACHINE})
			properties["v_i_r_t_u_a_l_m_a_c_h_i_n_e_s_c_a_l_e_s_e_t"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.VIRTUALMACHINESCALESET})
			properties["v_i_r_t_u_a_l_m_a_c_h_i_n_e_s_c_a_l_e_s_e_t_vm"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.VIRTUALMACHINESCALESETVM})
			properties["v_i_r_t_u_a_l_n_e_t_w_o_r_k_g_a_t_e_w_a_y"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.VIRTUALNETWORKGATEWAY})
			properties["v_i_r_t_u_a_l_n_e_t_w_o_r_k_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.VIRTUALNETWORKS})
			properties["v_p_n"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.VPN})
			properties["v_p_n_g_a_t_e_w_a_y"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.VPNGATEWAY})
			properties["v_p_n_g_a_t_e_w_a_y_s"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.VPNGATEWAYS})
			properties["v_p_n_h_a_g_a_t_e_w_a_y"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.VPNHAGATEWAY})
			properties["w_o_r_k_s_p_a_c_e"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.WORKSPACE})
			properties["w_o_r_k_s_p_a_c_e_d_i_r_e_c_t_o_r_y"] = SetCloudServiceSettingsSubResourceData([]*models.CloudServiceSettings{cloudServices.WORKSPACEDIRECTORY})
			d = append(d, &properties)
		}
	}
	return
}

func CloudServicesModel(d map[string]interface{}) *models.CloudServices {
	// assume that the incoming map only contains the relevant resource data
	var aCM *models.CloudServiceSettings = nil
	ACMList := utils.InterfaceSliceFromValue(d["a_c_m"])
	if len(ACMList) > 0 { // len(nil) = 0
		aCM = CloudServiceSettingsModel(utils.MapFromValue(ACMList[0]))
	}
	var aKSMANAGEDCLUSTER *models.CloudServiceSettings = nil
	AKSMANAGEDCLUSTERList := utils.InterfaceSliceFromValue(d["a_k_s_m_a_n_a_g_e_d_c_l_u_s_t_e_r"])
	if len(AKSMANAGEDCLUSTERList) > 0 { // len(nil) = 0
		aKSMANAGEDCLUSTER = CloudServiceSettingsModel(utils.MapFromValue(AKSMANAGEDCLUSTERList[0]))
	}
	var aLARMS *models.CloudServiceSettings = nil
	ALARMSList := utils.InterfaceSliceFromValue(d["a_l_a_r_m_s"])
	if len(ALARMSList) > 0 { // len(nil) = 0
		aLARMS = CloudServiceSettingsModel(utils.MapFromValue(ALARMSList[0]))
	}
	var aNALYSISSERVICE *models.CloudServiceSettings = nil
	ANALYSISSERVICEList := utils.InterfaceSliceFromValue(d["a_n_a_l_y_s_i_s_s_e_r_v_i_c_e"])
	if len(ANALYSISSERVICEList) > 0 { // len(nil) = 0
		aNALYSISSERVICE = CloudServiceSettingsModel(utils.MapFromValue(ANALYSISSERVICEList[0]))
	}
	var aPIGATEWAY *models.CloudServiceSettings = nil
	APIGATEWAYList := utils.InterfaceSliceFromValue(d["api_g_a_t_e_w_a_y"])
	if len(APIGATEWAYList) > 0 { // len(nil) = 0
		aPIGATEWAY = CloudServiceSettingsModel(utils.MapFromValue(APIGATEWAYList[0]))
	}
	var aPIGATEWAYV2 *models.CloudServiceSettings = nil
	APIGATEWAYV2List := utils.InterfaceSliceFromValue(d["api_g_a_t_e_w_a_y_v2"])
	if len(APIGATEWAYV2List) > 0 { // len(nil) = 0
		aPIGATEWAYV2 = CloudServiceSettingsModel(utils.MapFromValue(APIGATEWAYV2List[0]))
	}
	var aPIMANAGEMENT *models.CloudServiceSettings = nil
	APIMANAGEMENTList := utils.InterfaceSliceFromValue(d["api_m_a_n_a_g_e_m_e_n_t"])
	if len(APIMANAGEMENTList) > 0 { // len(nil) = 0
		aPIMANAGEMENT = CloudServiceSettingsModel(utils.MapFromValue(APIMANAGEMENTList[0]))
	}
	var aPPENGINE *models.CloudServiceSettings = nil
	APPENGINEList := utils.InterfaceSliceFromValue(d["a_p_p_e_n_g_i_n_e"])
	if len(APPENGINEList) > 0 { // len(nil) = 0
		aPPENGINE = CloudServiceSettingsModel(utils.MapFromValue(APPENGINEList[0]))
	}
	var aPPLICATIONELB *models.CloudServiceSettings = nil
	APPLICATIONELBList := utils.InterfaceSliceFromValue(d["a_p_p_l_i_c_a_t_i_o_n_e_l_b"])
	if len(APPLICATIONELBList) > 0 { // len(nil) = 0
		aPPLICATIONELB = CloudServiceSettingsModel(utils.MapFromValue(APPLICATIONELBList[0]))
	}
	var aPPLICATIONGATEWAY *models.CloudServiceSettings = nil
	APPLICATIONGATEWAYList := utils.InterfaceSliceFromValue(d["a_p_p_l_i_c_a_t_i_o_n_g_a_t_e_w_a_y"])
	if len(APPLICATIONGATEWAYList) > 0 { // len(nil) = 0
		aPPLICATIONGATEWAY = CloudServiceSettingsModel(utils.MapFromValue(APPLICATIONGATEWAYList[0]))
	}
	var aPPLICATIONINSIGHTS *models.CloudServiceSettings = nil
	APPLICATIONINSIGHTSList := utils.InterfaceSliceFromValue(d["a_p_p_l_i_c_a_t_i_o_n_i_n_s_i_g_h_t_s"])
	if len(APPLICATIONINSIGHTSList) > 0 { // len(nil) = 0
		aPPLICATIONINSIGHTS = CloudServiceSettingsModel(utils.MapFromValue(APPLICATIONINSIGHTSList[0]))
	}
	var aPPLICATIONMIGRATIONSERVICE *models.CloudServiceSettings = nil
	APPLICATIONMIGRATIONSERVICEList := utils.InterfaceSliceFromValue(d["a_p_p_l_i_c_a_t_i_o_n_m_i_g_r_a_t_i_o_n_s_e_r_v_i_c_e"])
	if len(APPLICATIONMIGRATIONSERVICEList) > 0 { // len(nil) = 0
		aPPLICATIONMIGRATIONSERVICE = CloudServiceSettingsModel(utils.MapFromValue(APPLICATIONMIGRATIONSERVICEList[0]))
	}
	var aPPSERVICE *models.CloudServiceSettings = nil
	APPSERVICEList := utils.InterfaceSliceFromValue(d["a_p_p_s_e_r_v_i_c_e"])
	if len(APPSERVICEList) > 0 { // len(nil) = 0
		aPPSERVICE = CloudServiceSettingsModel(utils.MapFromValue(APPSERVICEList[0]))
	}
	var aPPSERVICEENVIRONMENT *models.CloudServiceSettings = nil
	APPSERVICEENVIRONMENTList := utils.InterfaceSliceFromValue(d["a_p_p_s_e_r_v_i_c_e_e_n_v_i_r_o_n_m_e_n_t"])
	if len(APPSERVICEENVIRONMENTList) > 0 { // len(nil) = 0
		aPPSERVICEENVIRONMENT = CloudServiceSettingsModel(utils.MapFromValue(APPSERVICEENVIRONMENTList[0]))
	}
	var aPPSERVICEPLAN *models.CloudServiceSettings = nil
	APPSERVICEPLANList := utils.InterfaceSliceFromValue(d["a_p_p_s_e_r_v_i_c_e_p_l_a_n"])
	if len(APPSERVICEPLANList) > 0 { // len(nil) = 0
		aPPSERVICEPLAN = CloudServiceSettingsModel(utils.MapFromValue(APPSERVICEPLANList[0]))
	}
	var aPPSTREAM *models.CloudServiceSettings = nil
	APPSTREAMList := utils.InterfaceSliceFromValue(d["a_p_p_s_t_r_e_a_m"])
	if len(APPSTREAMList) > 0 { // len(nil) = 0
		aPPSTREAM = CloudServiceSettingsModel(utils.MapFromValue(APPSTREAMList[0]))
	}
	var aTHENA *models.CloudServiceSettings = nil
	ATHENAList := utils.InterfaceSliceFromValue(d["a_t_h_e_n_a"])
	if len(ATHENAList) > 0 { // len(nil) = 0
		aTHENA = CloudServiceSettingsModel(utils.MapFromValue(ATHENAList[0]))
	}
	var aUTOMATIONACCOUNT *models.CloudServiceSettings = nil
	AUTOMATIONACCOUNTList := utils.InterfaceSliceFromValue(d["a_u_t_o_m_a_t_i_o_n_a_c_c_o_u_n_t"])
	if len(AUTOMATIONACCOUNTList) > 0 { // len(nil) = 0
		aUTOMATIONACCOUNT = CloudServiceSettingsModel(utils.MapFromValue(AUTOMATIONACCOUNTList[0]))
	}
	var aUTOSCALING *models.CloudServiceSettings = nil
	AUTOSCALINGList := utils.InterfaceSliceFromValue(d["a_u_t_o_s_c_a_l_i_n_g"])
	if len(AUTOSCALINGList) > 0 { // len(nil) = 0
		aUTOSCALING = CloudServiceSettingsModel(utils.MapFromValue(AUTOSCALINGList[0]))
	}
	var bACKUP *models.CloudServiceSettings = nil
	BACKUPList := utils.InterfaceSliceFromValue(d["b_a_c_k_u_p"])
	if len(BACKUPList) > 0 { // len(nil) = 0
		bACKUP = CloudServiceSettingsModel(utils.MapFromValue(BACKUPList[0]))
	}
	var bACKUPPROTECTEDITEMS *models.CloudServiceSettings = nil
	BACKUPPROTECTEDITEMSList := utils.InterfaceSliceFromValue(d["b_a_c_k_u_p_p_r_o_t_e_c_t_e_d_i_t_e_m_s"])
	if len(BACKUPPROTECTEDITEMSList) > 0 { // len(nil) = 0
		bACKUPPROTECTEDITEMS = CloudServiceSettingsModel(utils.MapFromValue(BACKUPPROTECTEDITEMSList[0]))
	}
	var bACKUPPROTECTEDRESOURCE *models.CloudServiceSettings = nil
	BACKUPPROTECTEDRESOURCEList := utils.InterfaceSliceFromValue(d["b_a_c_k_u_p_p_r_o_t_e_c_t_e_d_r_e_s_o_u_r_c_e"])
	if len(BACKUPPROTECTEDRESOURCEList) > 0 { // len(nil) = 0
		bACKUPPROTECTEDRESOURCE = CloudServiceSettingsModel(utils.MapFromValue(BACKUPPROTECTEDRESOURCEList[0]))
	}
	var bATCHACCOUNT *models.CloudServiceSettings = nil
	BATCHACCOUNTList := utils.InterfaceSliceFromValue(d["b_a_t_c_h_a_c_c_o_u_n_t"])
	if len(BATCHACCOUNTList) > 0 { // len(nil) = 0
		bATCHACCOUNT = CloudServiceSettingsModel(utils.MapFromValue(BATCHACCOUNTList[0]))
	}
	var bEDROCK *models.CloudServiceSettings = nil
	BEDROCKList := utils.InterfaceSliceFromValue(d["b_e_d_r_o_c_k"])
	if len(BEDROCKList) > 0 { // len(nil) = 0
		bEDROCK = CloudServiceSettingsModel(utils.MapFromValue(BEDROCKList[0]))
	}
	var bLOBSTORAGE *models.CloudServiceSettings = nil
	BLOBSTORAGEList := utils.InterfaceSliceFromValue(d["b_l_o_b_s_t_o_r_a_g_e"])
	if len(BLOBSTORAGEList) > 0 { // len(nil) = 0
		bLOBSTORAGE = CloudServiceSettingsModel(utils.MapFromValue(BLOBSTORAGEList[0]))
	}
	var bOTSERVICES *models.CloudServiceSettings = nil
	BOTSERVICESList := utils.InterfaceSliceFromValue(d["b_o_t_s_e_r_v_i_c_e_s"])
	if len(BOTSERVICESList) > 0 { // len(nil) = 0
		bOTSERVICES = CloudServiceSettingsModel(utils.MapFromValue(BOTSERVICESList[0]))
	}
	var cDNPROFILE *models.CloudServiceSettings = nil
	CDNPROFILEList := utils.InterfaceSliceFromValue(d["c_d_n_p_r_o_f_i_l_e"])
	if len(CDNPROFILEList) > 0 { // len(nil) = 0
		cDNPROFILE = CloudServiceSettingsModel(utils.MapFromValue(CDNPROFILEList[0]))
	}
	var cLOUDAIPLATFORM *models.CloudServiceSettings = nil
	CLOUDAIPLATFORMList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_a_ip_l_a_t_f_o_r_m"])
	if len(CLOUDAIPLATFORMList) > 0 { // len(nil) = 0
		cLOUDAIPLATFORM = CloudServiceSettingsModel(utils.MapFromValue(CLOUDAIPLATFORMList[0]))
	}
	var cLOUDBIGTABLE *models.CloudServiceSettings = nil
	CLOUDBIGTABLEList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_b_i_g_t_a_b_l_e"])
	if len(CLOUDBIGTABLEList) > 0 { // len(nil) = 0
		cLOUDBIGTABLE = CloudServiceSettingsModel(utils.MapFromValue(CLOUDBIGTABLEList[0]))
	}
	var cLOUDCOMPOSER *models.CloudServiceSettings = nil
	CLOUDCOMPOSERList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_c_o_m_p_o_s_e_r"])
	if len(CLOUDCOMPOSERList) > 0 { // len(nil) = 0
		cLOUDCOMPOSER = CloudServiceSettingsModel(utils.MapFromValue(CLOUDCOMPOSERList[0]))
	}
	var cLOUDDATAFLOW *models.CloudServiceSettings = nil
	CLOUDDATAFLOWList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_d_a_t_a_f_l_o_w"])
	if len(CLOUDDATAFLOWList) > 0 { // len(nil) = 0
		cLOUDDATAFLOW = CloudServiceSettingsModel(utils.MapFromValue(CLOUDDATAFLOWList[0]))
	}
	var cLOUDDATAPROC *models.CloudServiceSettings = nil
	CLOUDDATAPROCList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_d_a_t_a_p_r_o_c"])
	if len(CLOUDDATAPROCList) > 0 { // len(nil) = 0
		cLOUDDATAPROC = CloudServiceSettingsModel(utils.MapFromValue(CLOUDDATAPROCList[0]))
	}
	var cLOUDDLP *models.CloudServiceSettings = nil
	CLOUDDLPList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_d_l_p"])
	if len(CLOUDDLPList) > 0 { // len(nil) = 0
		cLOUDDLP = CloudServiceSettingsModel(utils.MapFromValue(CLOUDDLPList[0]))
	}
	var cLOUDDNS *models.CloudServiceSettings = nil
	CLOUDDNSList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_dns"])
	if len(CLOUDDNSList) > 0 { // len(nil) = 0
		cLOUDDNS = CloudServiceSettingsModel(utils.MapFromValue(CLOUDDNSList[0]))
	}
	var cLOUDFILESTORE *models.CloudServiceSettings = nil
	CLOUDFILESTOREList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_f_i_l_e_s_t_o_r_e"])
	if len(CLOUDFILESTOREList) > 0 { // len(nil) = 0
		cLOUDFILESTORE = CloudServiceSettingsModel(utils.MapFromValue(CLOUDFILESTOREList[0]))
	}
	var cLOUDFIRESTORE *models.CloudServiceSettings = nil
	CLOUDFIRESTOREList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_f_i_r_e_s_t_o_r_e"])
	if len(CLOUDFIRESTOREList) > 0 { // len(nil) = 0
		cLOUDFIRESTORE = CloudServiceSettingsModel(utils.MapFromValue(CLOUDFIRESTOREList[0]))
	}
	var cLOUDFRONT *models.CloudServiceSettings = nil
	CLOUDFRONTList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_f_r_o_n_t"])
	if len(CLOUDFRONTList) > 0 { // len(nil) = 0
		cLOUDFRONT = CloudServiceSettingsModel(utils.MapFromValue(CLOUDFRONTList[0]))
	}
	var cLOUDFUNCTION *models.CloudServiceSettings = nil
	CLOUDFUNCTIONList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_f_u_n_c_t_i_o_n"])
	if len(CLOUDFUNCTIONList) > 0 { // len(nil) = 0
		cLOUDFUNCTION = CloudServiceSettingsModel(utils.MapFromValue(CLOUDFUNCTIONList[0]))
	}
	var cLOUDINTERCONNECT *models.CloudServiceSettings = nil
	CLOUDINTERCONNECTList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_i_n_t_e_r_c_o_n_n_e_c_t"])
	if len(CLOUDINTERCONNECTList) > 0 { // len(nil) = 0
		cLOUDINTERCONNECT = CloudServiceSettingsModel(utils.MapFromValue(CLOUDINTERCONNECTList[0]))
	}
	var cLOUDIOT *models.CloudServiceSettings = nil
	CLOUDIOTList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_i_o_t"])
	if len(CLOUDIOTList) > 0 { // len(nil) = 0
		cLOUDIOT = CloudServiceSettingsModel(utils.MapFromValue(CLOUDIOTList[0]))
	}
	var cLOUDPUBSUB *models.CloudServiceSettings = nil
	CLOUDPUBSUBList := utils.InterfaceSliceFromValue(d["c_l_o_udp_u_b_s_u_b"])
	if len(CLOUDPUBSUBList) > 0 { // len(nil) = 0
		cLOUDPUBSUB = CloudServiceSettingsModel(utils.MapFromValue(CLOUDPUBSUBList[0]))
	}
	var cLOUDREDIS *models.CloudServiceSettings = nil
	CLOUDREDISList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_r_e_d_i_s"])
	if len(CLOUDREDISList) > 0 { // len(nil) = 0
		cLOUDREDIS = CloudServiceSettingsModel(utils.MapFromValue(CLOUDREDISList[0]))
	}
	var cLOUDROUTER *models.CloudServiceSettings = nil
	CLOUDROUTERList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_r_o_u_t_e_r"])
	if len(CLOUDROUTERList) > 0 { // len(nil) = 0
		cLOUDROUTER = CloudServiceSettingsModel(utils.MapFromValue(CLOUDROUTERList[0]))
	}
	var cLOUDRUN *models.CloudServiceSettings = nil
	CLOUDRUNList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_r_u_n"])
	if len(CLOUDRUNList) > 0 { // len(nil) = 0
		cLOUDRUN = CloudServiceSettingsModel(utils.MapFromValue(CLOUDRUNList[0]))
	}
	var cLOUDSEARCH *models.CloudServiceSettings = nil
	CLOUDSEARCHList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_s_e_a_r_c_h"])
	if len(CLOUDSEARCHList) > 0 { // len(nil) = 0
		cLOUDSEARCH = CloudServiceSettingsModel(utils.MapFromValue(CLOUDSEARCHList[0]))
	}
	var cLOUDSPANNER *models.CloudServiceSettings = nil
	CLOUDSPANNERList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_s_p_a_n_n_e_r"])
	if len(CLOUDSPANNERList) > 0 { // len(nil) = 0
		cLOUDSPANNER = CloudServiceSettingsModel(utils.MapFromValue(CLOUDSPANNERList[0]))
	}
	var cLOUDSQL *models.CloudServiceSettings = nil
	CLOUDSQLList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_sql"])
	if len(CLOUDSQLList) > 0 { // len(nil) = 0
		cLOUDSQL = CloudServiceSettingsModel(utils.MapFromValue(CLOUDSQLList[0]))
	}
	var cLOUDSTORAGE *models.CloudServiceSettings = nil
	CLOUDSTORAGEList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_s_t_o_r_a_g_e"])
	if len(CLOUDSTORAGEList) > 0 { // len(nil) = 0
		cLOUDSTORAGE = CloudServiceSettingsModel(utils.MapFromValue(CLOUDSTORAGEList[0]))
	}
	var cLOUDTASKS *models.CloudServiceSettings = nil
	CLOUDTASKSList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_t_a_s_k_s"])
	if len(CLOUDTASKSList) > 0 { // len(nil) = 0
		cLOUDTASKS = CloudServiceSettingsModel(utils.MapFromValue(CLOUDTASKSList[0]))
	}
	var cLOUDTPU *models.CloudServiceSettings = nil
	CLOUDTPUList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_t_p_u"])
	if len(CLOUDTPUList) > 0 { // len(nil) = 0
		cLOUDTPU = CloudServiceSettingsModel(utils.MapFromValue(CLOUDTPUList[0]))
	}
	var cLOUDTRACE *models.CloudServiceSettings = nil
	CLOUDTRACEList := utils.InterfaceSliceFromValue(d["c_l_o_u_d_t_r_a_c_e"])
	if len(CLOUDTRACEList) > 0 { // len(nil) = 0
		cLOUDTRACE = CloudServiceSettingsModel(utils.MapFromValue(CLOUDTRACEList[0]))
	}
	var cODEBUILD *models.CloudServiceSettings = nil
	CODEBUILDList := utils.InterfaceSliceFromValue(d["c_o_d_e_b_ui_l_d"])
	if len(CODEBUILDList) > 0 { // len(nil) = 0
		cODEBUILD = CloudServiceSettingsModel(utils.MapFromValue(CODEBUILDList[0]))
	}
	var cOGNITIVESEARCH *models.CloudServiceSettings = nil
	COGNITIVESEARCHList := utils.InterfaceSliceFromValue(d["c_o_g_n_i_t_i_v_e_s_e_a_r_c_h"])
	if len(COGNITIVESEARCHList) > 0 { // len(nil) = 0
		cOGNITIVESEARCH = CloudServiceSettingsModel(utils.MapFromValue(COGNITIVESEARCHList[0]))
	}
	var cOGNITIVESERVICES *models.CloudServiceSettings = nil
	COGNITIVESERVICESList := utils.InterfaceSliceFromValue(d["c_o_g_n_i_t_i_v_e_s_e_r_v_i_c_e_s"])
	if len(COGNITIVESERVICESList) > 0 { // len(nil) = 0
		cOGNITIVESERVICES = CloudServiceSettingsModel(utils.MapFromValue(COGNITIVESERVICESList[0]))
	}
	var cOGNITO *models.CloudServiceSettings = nil
	COGNITOList := utils.InterfaceSliceFromValue(d["c_o_g_n_i_t_o"])
	if len(COGNITOList) > 0 { // len(nil) = 0
		cOGNITO = CloudServiceSettingsModel(utils.MapFromValue(COGNITOList[0]))
	}
	var cOMPUTEENGINE *models.CloudServiceSettings = nil
	COMPUTEENGINEList := utils.InterfaceSliceFromValue(d["c_o_m_p_u_t_e_e_n_g_i_n_e"])
	if len(COMPUTEENGINEList) > 0 { // len(nil) = 0
		cOMPUTEENGINE = CloudServiceSettingsModel(utils.MapFromValue(COMPUTEENGINEList[0]))
	}
	var cOMPUTEENGINEAUTOSCALER *models.CloudServiceSettings = nil
	COMPUTEENGINEAUTOSCALERList := utils.InterfaceSliceFromValue(d["c_o_m_p_u_t_e_e_n_g_i_n_e_a_u_t_o_s_c_a_l_e_r"])
	if len(COMPUTEENGINEAUTOSCALERList) > 0 { // len(nil) = 0
		cOMPUTEENGINEAUTOSCALER = CloudServiceSettingsModel(utils.MapFromValue(COMPUTEENGINEAUTOSCALERList[0]))
	}
	var cONTAINERAPPS *models.CloudServiceSettings = nil
	CONTAINERAPPSList := utils.InterfaceSliceFromValue(d["c_o_n_t_a_i_n_e_r_a_p_p_s"])
	if len(CONTAINERAPPSList) > 0 { // len(nil) = 0
		cONTAINERAPPS = CloudServiceSettingsModel(utils.MapFromValue(CONTAINERAPPSList[0]))
	}
	var cONTAINERINSTANCE *models.CloudServiceSettings = nil
	CONTAINERINSTANCEList := utils.InterfaceSliceFromValue(d["c_o_n_t_a_i_n_e_r_i_n_s_t_a_n_c_e"])
	if len(CONTAINERINSTANCEList) > 0 { // len(nil) = 0
		cONTAINERINSTANCE = CloudServiceSettingsModel(utils.MapFromValue(CONTAINERINSTANCEList[0]))
	}
	var cONTAINERREGISTRY *models.CloudServiceSettings = nil
	CONTAINERREGISTRYList := utils.InterfaceSliceFromValue(d["c_o_n_t_a_i_n_e_r_r_e_g_i_s_t_r_y"])
	if len(CONTAINERREGISTRYList) > 0 { // len(nil) = 0
		cONTAINERREGISTRY = CloudServiceSettingsModel(utils.MapFromValue(CONTAINERREGISTRYList[0]))
	}
	var cOSMOSDB *models.CloudServiceSettings = nil
	COSMOSDBList := utils.InterfaceSliceFromValue(d["c_o_s_m_o_s_d_b"])
	if len(COSMOSDBList) > 0 { // len(nil) = 0
		cOSMOSDB = CloudServiceSettingsModel(utils.MapFromValue(COSMOSDBList[0]))
	}
	var dATABRICKS *models.CloudServiceSettings = nil
	DATABRICKSList := utils.InterfaceSliceFromValue(d["d_a_t_a_b_r_i_c_k_s"])
	if len(DATABRICKSList) > 0 { // len(nil) = 0
		dATABRICKS = CloudServiceSettingsModel(utils.MapFromValue(DATABRICKSList[0]))
	}
	var dATAFACTORY *models.CloudServiceSettings = nil
	DATAFACTORYList := utils.InterfaceSliceFromValue(d["d_a_t_a_f_a_c_t_o_r_y"])
	if len(DATAFACTORYList) > 0 { // len(nil) = 0
		dATAFACTORY = CloudServiceSettingsModel(utils.MapFromValue(DATAFACTORYList[0]))
	}
	var dATALAKEANALYTICS *models.CloudServiceSettings = nil
	DATALAKEANALYTICSList := utils.InterfaceSliceFromValue(d["d_a_t_a_l_a_k_e_a_n_a_l_y_t_i_c_s"])
	if len(DATALAKEANALYTICSList) > 0 { // len(nil) = 0
		dATALAKEANALYTICS = CloudServiceSettingsModel(utils.MapFromValue(DATALAKEANALYTICSList[0]))
	}
	var dATALAKESTORE *models.CloudServiceSettings = nil
	DATALAKESTOREList := utils.InterfaceSliceFromValue(d["d_a_t_a_l_a_k_e_s_t_o_r_e"])
	if len(DATALAKESTOREList) > 0 { // len(nil) = 0
		dATALAKESTORE = CloudServiceSettingsModel(utils.MapFromValue(DATALAKESTOREList[0]))
	}
	var dBCLUSTER *models.CloudServiceSettings = nil
	DBCLUSTERList := utils.InterfaceSliceFromValue(d["d_b_c_l_u_s_t_e_r"])
	if len(DBCLUSTERList) > 0 { // len(nil) = 0
		dBCLUSTER = CloudServiceSettingsModel(utils.MapFromValue(DBCLUSTERList[0]))
	}
	var dIRECTCONNECT *models.CloudServiceSettings = nil
	DIRECTCONNECTList := utils.InterfaceSliceFromValue(d["d_i_r_e_c_t_c_o_n_n_e_c_t"])
	if len(DIRECTCONNECTList) > 0 { // len(nil) = 0
		dIRECTCONNECT = CloudServiceSettingsModel(utils.MapFromValue(DIRECTCONNECTList[0]))
	}
	var dIRECTCONNECTVIRTUALINTERFACE *models.CloudServiceSettings = nil
	DIRECTCONNECT_VIRTUALINTERFACEList := utils.InterfaceSliceFromValue(d["d_i_r_e_c_t_c_o_n_n_e_c_t_v_i_r_t_u_a_l_i_n_t_e_r_f_a_c_e"])
	if len(DIRECTCONNECT_VIRTUALINTERFACEList) > 0 { // len(nil) = 0
		dIRECTCONNECTVIRTUALINTERFACE = CloudServiceSettingsModel(utils.MapFromValue(DIRECTCONNECT_VIRTUALINTERFACEList[0]))
	}
	var dISKS *models.CloudServiceSettings = nil
	DISKSList := utils.InterfaceSliceFromValue(d["d_i_s_k_s"])
	if len(DISKSList) > 0 { // len(nil) = 0
		dISKS = CloudServiceSettingsModel(utils.MapFromValue(DISKSList[0]))
	}
	var dMSREPLICATION *models.CloudServiceSettings = nil
	DMSREPLICATIONList := utils.InterfaceSliceFromValue(d["d_m_s_r_e_p_l_i_c_a_t_i_o_n"])
	if len(DMSREPLICATIONList) > 0 { // len(nil) = 0
		dMSREPLICATION = CloudServiceSettingsModel(utils.MapFromValue(DMSREPLICATIONList[0]))
	}
	var dMSREPLICATIONTASKS *models.CloudServiceSettings = nil
	DMSREPLICATIONTASKSList := utils.InterfaceSliceFromValue(d["d_m_s_r_e_p_l_i_c_a_t_i_o_n_t_a_s_k_s"])
	if len(DMSREPLICATIONTASKSList) > 0 { // len(nil) = 0
		dMSREPLICATIONTASKS = CloudServiceSettingsModel(utils.MapFromValue(DMSREPLICATIONTASKSList[0]))
	}
	var dOCDB *models.CloudServiceSettings = nil
	DOCDBList := utils.InterfaceSliceFromValue(d["d_o_c_d_b"])
	if len(DOCDBList) > 0 { // len(nil) = 0
		dOCDB = CloudServiceSettingsModel(utils.MapFromValue(DOCDBList[0]))
	}
	var dYNAMODB *models.CloudServiceSettings = nil
	DYNAMODBList := utils.InterfaceSliceFromValue(d["d_y_n_a_m_o_d_b"])
	if len(DYNAMODBList) > 0 { // len(nil) = 0
		dYNAMODB = CloudServiceSettingsModel(utils.MapFromValue(DYNAMODBList[0]))
	}
	var eBS *models.CloudServiceSettings = nil
	EBSList := utils.InterfaceSliceFromValue(d["e_b_s"])
	if len(EBSList) > 0 { // len(nil) = 0
		eBS = CloudServiceSettingsModel(utils.MapFromValue(EBSList[0]))
	}
	var eC2 *models.CloudServiceSettings = nil
	EC2List := utils.InterfaceSliceFromValue(d["e_c2"])
	if len(EC2List) > 0 { // len(nil) = 0
		eC2 = CloudServiceSettingsModel(utils.MapFromValue(EC2List[0]))
	}
	var eCR *models.CloudServiceSettings = nil
	ECRList := utils.InterfaceSliceFromValue(d["e_c_r"])
	if len(ECRList) > 0 { // len(nil) = 0
		eCR = CloudServiceSettingsModel(utils.MapFromValue(ECRList[0]))
	}
	var eCS *models.CloudServiceSettings = nil
	ECSList := utils.InterfaceSliceFromValue(d["e_c_s"])
	if len(ECSList) > 0 { // len(nil) = 0
		eCS = CloudServiceSettingsModel(utils.MapFromValue(ECSList[0]))
	}
	var eFS *models.CloudServiceSettings = nil
	EFSList := utils.InterfaceSliceFromValue(d["e_f_s"])
	if len(EFSList) > 0 { // len(nil) = 0
		eFS = CloudServiceSettingsModel(utils.MapFromValue(EFSList[0]))
	}
	var eKS *models.CloudServiceSettings = nil
	EKSList := utils.InterfaceSliceFromValue(d["e_k_s"])
	if len(EKSList) > 0 { // len(nil) = 0
		eKS = CloudServiceSettingsModel(utils.MapFromValue(EKSList[0]))
	}
	var eLASTICACHE *models.CloudServiceSettings = nil
	ELASTICACHEList := utils.InterfaceSliceFromValue(d["e_l_a_s_t_i_c_a_c_h_e"])
	if len(ELASTICACHEList) > 0 { // len(nil) = 0
		eLASTICACHE = CloudServiceSettingsModel(utils.MapFromValue(ELASTICACHEList[0]))
	}
	var eLASTICBEANSTALK *models.CloudServiceSettings = nil
	ELASTICBEANSTALKList := utils.InterfaceSliceFromValue(d["e_l_a_s_t_i_c_b_e_a_n_s_t_a_l_k"])
	if len(ELASTICBEANSTALKList) > 0 { // len(nil) = 0
		eLASTICBEANSTALK = CloudServiceSettingsModel(utils.MapFromValue(ELASTICBEANSTALKList[0]))
	}
	var eLASTICSEARCH *models.CloudServiceSettings = nil
	ELASTICSEARCHList := utils.InterfaceSliceFromValue(d["e_l_a_s_t_i_c_s_e_a_r_c_h"])
	if len(ELASTICSEARCHList) > 0 { // len(nil) = 0
		eLASTICSEARCH = CloudServiceSettingsModel(utils.MapFromValue(ELASTICSEARCHList[0]))
	}
	var eLASTICTRANSCODER *models.CloudServiceSettings = nil
	ELASTICTRANSCODERList := utils.InterfaceSliceFromValue(d["e_l_a_s_t_i_c_t_r_a_n_s_c_o_d_e_r"])
	if len(ELASTICTRANSCODERList) > 0 { // len(nil) = 0
		eLASTICTRANSCODER = CloudServiceSettingsModel(utils.MapFromValue(ELASTICTRANSCODERList[0]))
	}
	var eLB *models.CloudServiceSettings = nil
	ELBList := utils.InterfaceSliceFromValue(d["e_l_b"])
	if len(ELBList) > 0 { // len(nil) = 0
		eLB = CloudServiceSettingsModel(utils.MapFromValue(ELBList[0]))
	}
	var eMR *models.CloudServiceSettings = nil
	EMRList := utils.InterfaceSliceFromValue(d["e_m_r"])
	if len(EMRList) > 0 { // len(nil) = 0
		eMR = CloudServiceSettingsModel(utils.MapFromValue(EMRList[0]))
	}
	var eVENTBRIDGE *models.CloudServiceSettings = nil
	EVENTBRIDGEList := utils.InterfaceSliceFromValue(d["e_v_e_n_t_b_r_id_g_e"])
	if len(EVENTBRIDGEList) > 0 { // len(nil) = 0
		eVENTBRIDGE = CloudServiceSettingsModel(utils.MapFromValue(EVENTBRIDGEList[0]))
	}
	var eVENTGRID *models.CloudServiceSettings = nil
	EVENTGRIDList := utils.InterfaceSliceFromValue(d["e_v_e_n_t_g_r_id"])
	if len(EVENTGRIDList) > 0 { // len(nil) = 0
		eVENTGRID = CloudServiceSettingsModel(utils.MapFromValue(EVENTGRIDList[0]))
	}
	var eVENTHUB *models.CloudServiceSettings = nil
	EVENTHUBList := utils.InterfaceSliceFromValue(d["e_v_e_n_t_h_u_b"])
	if len(EVENTHUBList) > 0 { // len(nil) = 0
		eVENTHUB = CloudServiceSettingsModel(utils.MapFromValue(EVENTHUBList[0]))
	}
	var eXPRESSROUTECIRCUIT *models.CloudServiceSettings = nil
	EXPRESSROUTECIRCUITList := utils.InterfaceSliceFromValue(d["e_x_p_r_e_s_s_r_o_u_t_e_c_i_r_c_ui_t"])
	if len(EXPRESSROUTECIRCUITList) > 0 { // len(nil) = 0
		eXPRESSROUTECIRCUIT = CloudServiceSettingsModel(utils.MapFromValue(EXPRESSROUTECIRCUITList[0]))
	}
	var fILESTORAGE *models.CloudServiceSettings = nil
	FILESTORAGEList := utils.InterfaceSliceFromValue(d["f_i_l_e_s_t_o_r_a_g_e"])
	if len(FILESTORAGEList) > 0 { // len(nil) = 0
		fILESTORAGE = CloudServiceSettingsModel(utils.MapFromValue(FILESTORAGEList[0]))
	}
	var fIREHOSE *models.CloudServiceSettings = nil
	FIREHOSEList := utils.InterfaceSliceFromValue(d["f_i_r_e_h_o_s_e"])
	if len(FIREHOSEList) > 0 { // len(nil) = 0
		fIREHOSE = CloudServiceSettingsModel(utils.MapFromValue(FIREHOSEList[0]))
	}
	var fIREWALL *models.CloudServiceSettings = nil
	FIREWALLList := utils.InterfaceSliceFromValue(d["f_i_r_e_w_a_l_l"])
	if len(FIREWALLList) > 0 { // len(nil) = 0
		fIREWALL = CloudServiceSettingsModel(utils.MapFromValue(FIREWALLList[0]))
	}
	var fRONTDOORS *models.CloudServiceSettings = nil
	FRONTDOORSList := utils.InterfaceSliceFromValue(d["f_r_o_n_t_d_o_o_r_s"])
	if len(FRONTDOORSList) > 0 { // len(nil) = 0
		fRONTDOORS = CloudServiceSettingsModel(utils.MapFromValue(FRONTDOORSList[0]))
	}
	var fSX *models.CloudServiceSettings = nil
	FSXList := utils.InterfaceSliceFromValue(d["f_s_x"])
	if len(FSXList) > 0 { // len(nil) = 0
		fSX = CloudServiceSettingsModel(utils.MapFromValue(FSXList[0]))
	}
	var fUNCTION *models.CloudServiceSettings = nil
	FUNCTIONList := utils.InterfaceSliceFromValue(d["f_u_n_c_t_i_o_n"])
	if len(FUNCTIONList) > 0 { // len(nil) = 0
		fUNCTION = CloudServiceSettingsModel(utils.MapFromValue(FUNCTIONList[0]))
	}
	var gATEWAYELB *models.CloudServiceSettings = nil
	GATEWAYELBList := utils.InterfaceSliceFromValue(d["g_a_t_e_w_a_y_e_l_b"])
	if len(GATEWAYELBList) > 0 { // len(nil) = 0
		gATEWAYELB = CloudServiceSettingsModel(utils.MapFromValue(GATEWAYELBList[0]))
	}
	var gLOBALNETWORKS *models.CloudServiceSettings = nil
	GLOBAL_NETWORKSList := utils.InterfaceSliceFromValue(d["g_l_o_b_a_l_n_e_t_w_o_r_k_s"])
	if len(GLOBAL_NETWORKSList) > 0 { // len(nil) = 0
		gLOBALNETWORKS = CloudServiceSettingsModel(utils.MapFromValue(GLOBAL_NETWORKSList[0]))
	}
	var gLUE *models.CloudServiceSettings = nil
	GLUEList := utils.InterfaceSliceFromValue(d["g_l_u_e"])
	if len(GLUEList) > 0 { // len(nil) = 0
		gLUE = CloudServiceSettingsModel(utils.MapFromValue(GLUEList[0]))
	}
	var hDINSIGHT *models.CloudServiceSettings = nil
	HDINSIGHTList := utils.InterfaceSliceFromValue(d["h_d_i_n_s_i_g_h_t"])
	if len(HDINSIGHTList) > 0 { // len(nil) = 0
		hDINSIGHT = CloudServiceSettingsModel(utils.MapFromValue(HDINSIGHTList[0]))
	}
	var hTTPSLOADBALANCER *models.CloudServiceSettings = nil
	HTTPSLOADBALANCERList := utils.InterfaceSliceFromValue(d["https_l_o_a_d_b_a_l_a_n_c_e_r"])
	if len(HTTPSLOADBALANCERList) > 0 { // len(nil) = 0
		hTTPSLOADBALANCER = CloudServiceSettingsModel(utils.MapFromValue(HTTPSLOADBALANCERList[0]))
	}
	var iNTERCONNECTATTACHMENT *models.CloudServiceSettings = nil
	INTERCONNECTATTACHMENTList := utils.InterfaceSliceFromValue(d["i_n_t_e_r_c_o_n_n_e_c_t_a_t_t_a_c_h_m_e_n_t"])
	if len(INTERCONNECTATTACHMENTList) > 0 { // len(nil) = 0
		iNTERCONNECTATTACHMENT = CloudServiceSettingsModel(utils.MapFromValue(INTERCONNECTATTACHMENTList[0]))
	}
	var iOTHUB *models.CloudServiceSettings = nil
	IOTHUBList := utils.InterfaceSliceFromValue(d["i_o_t_h_u_b"])
	if len(IOTHUBList) > 0 { // len(nil) = 0
		iOTHUB = CloudServiceSettingsModel(utils.MapFromValue(IOTHUBList[0]))
	}
	var kEYVAULT *models.CloudServiceSettings = nil
	KEYVAULTList := utils.InterfaceSliceFromValue(d["k_e_y_v_a_u_l_t"])
	if len(KEYVAULTList) > 0 { // len(nil) = 0
		kEYVAULT = CloudServiceSettingsModel(utils.MapFromValue(KEYVAULTList[0]))
	}
	var kINESIS *models.CloudServiceSettings = nil
	KINESISList := utils.InterfaceSliceFromValue(d["k_i_n_e_s_i_s"])
	if len(KINESISList) > 0 { // len(nil) = 0
		kINESIS = CloudServiceSettingsModel(utils.MapFromValue(KINESISList[0]))
	}
	var kINESISVIDEO *models.CloudServiceSettings = nil
	KINESISVIDEOList := utils.InterfaceSliceFromValue(d["k_i_n_e_s_i_s_v_id_e_o"])
	if len(KINESISVIDEOList) > 0 { // len(nil) = 0
		kINESISVIDEO = CloudServiceSettingsModel(utils.MapFromValue(KINESISVIDEOList[0]))
	}
	var lAMBDA *models.CloudServiceSettings = nil
	LAMBDAList := utils.InterfaceSliceFromValue(d["l_a_m_b_d_a"])
	if len(LAMBDAList) > 0 { // len(nil) = 0
		lAMBDA = CloudServiceSettingsModel(utils.MapFromValue(LAMBDAList[0]))
	}
	var lOADBALANCERS *models.CloudServiceSettings = nil
	LOADBALANCERSList := utils.InterfaceSliceFromValue(d["l_o_a_d_b_a_l_a_n_c_e_r_s"])
	if len(LOADBALANCERSList) > 0 { // len(nil) = 0
		lOADBALANCERS = CloudServiceSettingsModel(utils.MapFromValue(LOADBALANCERSList[0]))
	}
	var lOGANALYTICSWORKSPACES *models.CloudServiceSettings = nil
	LOGANALYTICSWORKSPACESList := utils.InterfaceSliceFromValue(d["l_o_g_a_n_a_l_y_t_i_c_s_w_o_r_k_s_p_a_c_e_s"])
	if len(LOGANALYTICSWORKSPACESList) > 0 { // len(nil) = 0
		lOGANALYTICSWORKSPACES = CloudServiceSettingsModel(utils.MapFromValue(LOGANALYTICSWORKSPACESList[0]))
	}
	var lOGICAPPS *models.CloudServiceSettings = nil
	LOGICAPPSList := utils.InterfaceSliceFromValue(d["l_o_g_i_c_a_p_p_s"])
	if len(LOGICAPPSList) > 0 { // len(nil) = 0
		lOGICAPPS = CloudServiceSettingsModel(utils.MapFromValue(LOGICAPPSList[0]))
	}
	var mANAGEDSERVICEFORMICROSOFTAD *models.CloudServiceSettings = nil
	MANAGEDSERVICEFORMICROSOFTADList := utils.InterfaceSliceFromValue(d["m_a_n_a_g_e_d_s_e_r_v_i_c_e_f_o_r_m_i_c_r_o_s_o_f_t_a_d"])
	if len(MANAGEDSERVICEFORMICROSOFTADList) > 0 { // len(nil) = 0
		mANAGEDSERVICEFORMICROSOFTAD = CloudServiceSettingsModel(utils.MapFromValue(MANAGEDSERVICEFORMICROSOFTADList[0]))
	}
	var mARIADB *models.CloudServiceSettings = nil
	MARIADBList := utils.InterfaceSliceFromValue(d["m_a_r_i_a_d_b"])
	if len(MARIADBList) > 0 { // len(nil) = 0
		mARIADB = CloudServiceSettingsModel(utils.MapFromValue(MARIADBList[0]))
	}
	var mEDIACONNECT *models.CloudServiceSettings = nil
	MEDIACONNECTList := utils.InterfaceSliceFromValue(d["m_e_d_i_a_c_o_n_n_e_c_t"])
	if len(MEDIACONNECTList) > 0 { // len(nil) = 0
		mEDIACONNECT = CloudServiceSettingsModel(utils.MapFromValue(MEDIACONNECTList[0]))
	}
	var mEDIACONVERT *models.CloudServiceSettings = nil
	MEDIACONVERTList := utils.InterfaceSliceFromValue(d["m_e_d_i_a_c_o_n_v_e_r_t"])
	if len(MEDIACONVERTList) > 0 { // len(nil) = 0
		mEDIACONVERT = CloudServiceSettingsModel(utils.MapFromValue(MEDIACONVERTList[0]))
	}
	var mEDIAPACKAGELIVE *models.CloudServiceSettings = nil
	MEDIAPACKAGELIVEList := utils.InterfaceSliceFromValue(d["m_e_d_i_a_p_a_c_k_a_g_e_l_i_v_e"])
	if len(MEDIAPACKAGELIVEList) > 0 { // len(nil) = 0
		mEDIAPACKAGELIVE = CloudServiceSettingsModel(utils.MapFromValue(MEDIAPACKAGELIVEList[0]))
	}
	var mEDIAPACKAGEVOD *models.CloudServiceSettings = nil
	MEDIAPACKAGEVODList := utils.InterfaceSliceFromValue(d["m_e_d_i_a_p_a_c_k_a_g_e_v_o_d"])
	if len(MEDIAPACKAGEVODList) > 0 { // len(nil) = 0
		mEDIAPACKAGEVOD = CloudServiceSettingsModel(utils.MapFromValue(MEDIAPACKAGEVODList[0]))
	}
	var mEDIASTORE *models.CloudServiceSettings = nil
	MEDIASTOREList := utils.InterfaceSliceFromValue(d["m_e_d_i_a_s_t_o_r_e"])
	if len(MEDIASTOREList) > 0 { // len(nil) = 0
		mEDIASTORE = CloudServiceSettingsModel(utils.MapFromValue(MEDIASTOREList[0]))
	}
	var mEDIATAILOR *models.CloudServiceSettings = nil
	MEDIATAILORList := utils.InterfaceSliceFromValue(d["m_e_d_i_a_t_a_i_l_o_r"])
	if len(MEDIATAILORList) > 0 { // len(nil) = 0
		mEDIATAILOR = CloudServiceSettingsModel(utils.MapFromValue(MEDIATAILORList[0]))
	}
	var mLWORKSPACES *models.CloudServiceSettings = nil
	MLWORKSPACESList := utils.InterfaceSliceFromValue(d["m_l_w_o_r_k_s_p_a_c_e_s"])
	if len(MLWORKSPACESList) > 0 { // len(nil) = 0
		mLWORKSPACES = CloudServiceSettingsModel(utils.MapFromValue(MLWORKSPACESList[0]))
	}
	var mQ *models.CloudServiceSettings = nil
	MQList := utils.InterfaceSliceFromValue(d["m_q"])
	if len(MQList) > 0 { // len(nil) = 0
		mQ = CloudServiceSettingsModel(utils.MapFromValue(MQList[0]))
	}
	var mSKBROKER *models.CloudServiceSettings = nil
	MSKBROKERList := utils.InterfaceSliceFromValue(d["m_s_k_b_r_o_k_e_r"])
	if len(MSKBROKERList) > 0 { // len(nil) = 0
		mSKBROKER = CloudServiceSettingsModel(utils.MapFromValue(MSKBROKERList[0]))
	}
	var mSKCLUSTER *models.CloudServiceSettings = nil
	MSKCLUSTERList := utils.InterfaceSliceFromValue(d["m_s_k_c_l_u_s_t_e_r"])
	if len(MSKCLUSTERList) > 0 { // len(nil) = 0
		mSKCLUSTER = CloudServiceSettingsModel(utils.MapFromValue(MSKCLUSTERList[0]))
	}
	var mYSQL *models.CloudServiceSettings = nil
	MYSQLList := utils.InterfaceSliceFromValue(d["m_y_sql"])
	if len(MYSQLList) > 0 { // len(nil) = 0
		mYSQL = CloudServiceSettingsModel(utils.MapFromValue(MYSQLList[0]))
	}
	var mYSQLFLEXIBLE *models.CloudServiceSettings = nil
	MYSQLFLEXIBLEList := utils.InterfaceSliceFromValue(d["m_y_sql_f_l_e_x_i_b_l_e"])
	if len(MYSQLFLEXIBLEList) > 0 { // len(nil) = 0
		mYSQLFLEXIBLE = CloudServiceSettingsModel(utils.MapFromValue(MYSQLFLEXIBLEList[0]))
	}
	var nATGATEWAY *models.CloudServiceSettings = nil
	NATGATEWAYList := utils.InterfaceSliceFromValue(d["n_a_t_g_a_t_e_w_a_y"])
	if len(NATGATEWAYList) > 0 { // len(nil) = 0
		nATGATEWAY = CloudServiceSettingsModel(utils.MapFromValue(NATGATEWAYList[0]))
	}
	var nATGATEWAYS *models.CloudServiceSettings = nil
	NATGATEWAYSList := utils.InterfaceSliceFromValue(d["n_a_t_g_a_t_e_w_a_y_s"])
	if len(NATGATEWAYSList) > 0 { // len(nil) = 0
		nATGATEWAYS = CloudServiceSettingsModel(utils.MapFromValue(NATGATEWAYSList[0]))
	}
	var nETAPPPOOLS *models.CloudServiceSettings = nil
	NETAPPPOOLSList := utils.InterfaceSliceFromValue(d["n_e_t_a_p_p_p_o_o_l_s"])
	if len(NETAPPPOOLSList) > 0 { // len(nil) = 0
		nETAPPPOOLS = CloudServiceSettingsModel(utils.MapFromValue(NETAPPPOOLSList[0]))
	}
	var nETWORKELB *models.CloudServiceSettings = nil
	NETWORKELBList := utils.InterfaceSliceFromValue(d["n_e_t_w_o_r_k_e_l_b"])
	if len(NETWORKELBList) > 0 { // len(nil) = 0
		nETWORKELB = CloudServiceSettingsModel(utils.MapFromValue(NETWORKELBList[0]))
	}
	var nETWORKINTERFACE *models.CloudServiceSettings = nil
	NETWORKINTERFACEList := utils.InterfaceSliceFromValue(d["n_e_t_w_o_r_k_i_n_t_e_r_f_a_c_e"])
	if len(NETWORKINTERFACEList) > 0 { // len(nil) = 0
		nETWORKINTERFACE = CloudServiceSettingsModel(utils.MapFromValue(NETWORKINTERFACEList[0]))
	}
	var nETWORKLOADBALANCER *models.CloudServiceSettings = nil
	NETWORKLOADBALANCERList := utils.InterfaceSliceFromValue(d["n_e_t_w_o_r_k_l_o_a_d_b_a_l_a_n_c_e_r"])
	if len(NETWORKLOADBALANCERList) > 0 { // len(nil) = 0
		nETWORKLOADBALANCER = CloudServiceSettingsModel(utils.MapFromValue(NETWORKLOADBALANCERList[0]))
	}
	var nOTIFICATIONHUBS *models.CloudServiceSettings = nil
	NOTIFICATIONHUBSList := utils.InterfaceSliceFromValue(d["n_o_t_i_f_i_c_a_t_i_o_n_h_u_b_s"])
	if len(NOTIFICATIONHUBSList) > 0 { // len(nil) = 0
		nOTIFICATIONHUBS = CloudServiceSettingsModel(utils.MapFromValue(NOTIFICATIONHUBSList[0]))
	}
	var oCIAUTONOMOUSDATABASE *models.CloudServiceSettings = nil
	OCIAUTONOMOUSDATABASEList := utils.InterfaceSliceFromValue(d["o_c_i_a_u_t_o_n_o_m_o_u_s_d_a_t_a_b_a_s_e"])
	if len(OCIAUTONOMOUSDATABASEList) > 0 { // len(nil) = 0
		oCIAUTONOMOUSDATABASE = CloudServiceSettingsModel(utils.MapFromValue(OCIAUTONOMOUSDATABASEList[0]))
	}
	var oCIBLOCKSTORAGE *models.CloudServiceSettings = nil
	OCIBLOCKSTORAGEList := utils.InterfaceSliceFromValue(d["o_c_i_b_l_o_c_k_s_t_o_r_a_g_e"])
	if len(OCIBLOCKSTORAGEList) > 0 { // len(nil) = 0
		oCIBLOCKSTORAGE = CloudServiceSettingsModel(utils.MapFromValue(OCIBLOCKSTORAGEList[0]))
	}
	var oCICOMPUTE *models.CloudServiceSettings = nil
	OCICOMPUTEList := utils.InterfaceSliceFromValue(d["o_c_i_c_o_m_p_u_t_e"])
	if len(OCICOMPUTEList) > 0 { // len(nil) = 0
		oCICOMPUTE = CloudServiceSettingsModel(utils.MapFromValue(OCICOMPUTEList[0]))
	}
	var oCIDYNAMICROUTINGGATEWAY *models.CloudServiceSettings = nil
	OCIDYNAMICROUTINGGATEWAYList := utils.InterfaceSliceFromValue(d["o_c_id_y_n_a_m_i_c_r_o_u_t_i_n_g_g_a_t_e_w_a_y"])
	if len(OCIDYNAMICROUTINGGATEWAYList) > 0 { // len(nil) = 0
		oCIDYNAMICROUTINGGATEWAY = CloudServiceSettingsModel(utils.MapFromValue(OCIDYNAMICROUTINGGATEWAYList[0]))
	}
	var oCIFUNCTIONS *models.CloudServiceSettings = nil
	OCIFUNCTIONSList := utils.InterfaceSliceFromValue(d["o_c_i_f_u_n_c_t_i_o_n_s"])
	if len(OCIFUNCTIONSList) > 0 { // len(nil) = 0
		oCIFUNCTIONS = CloudServiceSettingsModel(utils.MapFromValue(OCIFUNCTIONSList[0]))
	}
	var oCIOBJECTSTORAGE *models.CloudServiceSettings = nil
	OCIOBJECTSTORAGEList := utils.InterfaceSliceFromValue(d["o_c_i_o_b_j_e_c_t_s_t_o_r_a_g_e"])
	if len(OCIOBJECTSTORAGEList) > 0 { // len(nil) = 0
		oCIOBJECTSTORAGE = CloudServiceSettingsModel(utils.MapFromValue(OCIOBJECTSTORAGEList[0]))
	}
	var oCISITETOSITEVPN *models.CloudServiceSettings = nil
	OCISITETOSITEVPNList := utils.InterfaceSliceFromValue(d["o_c_i_s_i_t_e_t_o_s_i_t_e_v_p_n"])
	if len(OCISITETOSITEVPNList) > 0 { // len(nil) = 0
		oCISITETOSITEVPN = CloudServiceSettingsModel(utils.MapFromValue(OCISITETOSITEVPNList[0]))
	}
	var oPENAISERVICES *models.CloudServiceSettings = nil
	OPENAISERVICESList := utils.InterfaceSliceFromValue(d["o_p_e_n_a_i_s_e_r_v_i_c_e_s"])
	if len(OPENAISERVICESList) > 0 { // len(nil) = 0
		oPENAISERVICES = CloudServiceSettingsModel(utils.MapFromValue(OPENAISERVICESList[0]))
	}
	var oPSWORKS *models.CloudServiceSettings = nil
	OPSWORKSList := utils.InterfaceSliceFromValue(d["o_p_s_w_o_r_k_s"])
	if len(OPSWORKSList) > 0 { // len(nil) = 0
		oPSWORKS = CloudServiceSettingsModel(utils.MapFromValue(OPSWORKSList[0]))
	}
	var pOSTGRESQL *models.CloudServiceSettings = nil
	POSTGRESQLList := utils.InterfaceSliceFromValue(d["p_o_s_t_g_r_e_sql"])
	if len(POSTGRESQLList) > 0 { // len(nil) = 0
		pOSTGRESQL = CloudServiceSettingsModel(utils.MapFromValue(POSTGRESQLList[0]))
	}
	var pOSTGRESQLCITUS *models.CloudServiceSettings = nil
	POSTGRESQLCITUSList := utils.InterfaceSliceFromValue(d["p_o_s_t_g_r_e_sql_c_i_t_u_s"])
	if len(POSTGRESQLCITUSList) > 0 { // len(nil) = 0
		pOSTGRESQLCITUS = CloudServiceSettingsModel(utils.MapFromValue(POSTGRESQLCITUSList[0]))
	}
	var pOSTGRESQLFLEXIBLE *models.CloudServiceSettings = nil
	POSTGRESQLFLEXIBLEList := utils.InterfaceSliceFromValue(d["p_o_s_t_g_r_e_sql_f_l_e_x_i_b_l_e"])
	if len(POSTGRESQLFLEXIBLEList) > 0 { // len(nil) = 0
		pOSTGRESQLFLEXIBLE = CloudServiceSettingsModel(utils.MapFromValue(POSTGRESQLFLEXIBLEList[0]))
	}
	var pOWERBIEMBEDDED *models.CloudServiceSettings = nil
	POWERBIEMBEDDEDList := utils.InterfaceSliceFromValue(d["p_o_w_e_r_b_i_e_m_b_e_d_d_e_d"])
	if len(POWERBIEMBEDDEDList) > 0 { // len(nil) = 0
		pOWERBIEMBEDDED = CloudServiceSettingsModel(utils.MapFromValue(POWERBIEMBEDDEDList[0]))
	}
	var pRIVATELINKENDPOINTS *models.CloudServiceSettings = nil
	PRIVATELINK_ENDPOINTSList := utils.InterfaceSliceFromValue(d["p_r_i_v_a_t_e_l_i_n_k_e_n_d_p_o_i_n_t_s"])
	if len(PRIVATELINK_ENDPOINTSList) > 0 { // len(nil) = 0
		pRIVATELINKENDPOINTS = CloudServiceSettingsModel(utils.MapFromValue(PRIVATELINK_ENDPOINTSList[0]))
	}
	var pRIVATELINKSERVICES *models.CloudServiceSettings = nil
	PRIVATELINK_SERVICESList := utils.InterfaceSliceFromValue(d["p_r_i_v_a_t_e_l_i_n_k_s_e_r_v_i_c_e_s"])
	if len(PRIVATELINK_SERVICESList) > 0 { // len(nil) = 0
		pRIVATELINKSERVICES = CloudServiceSettingsModel(utils.MapFromValue(PRIVATELINK_SERVICESList[0]))
	}
	var pUBLICIP *models.CloudServiceSettings = nil
	PUBLICIPList := utils.InterfaceSliceFromValue(d["p_u_b_l_i_c_ip"])
	if len(PUBLICIPList) > 0 { // len(nil) = 0
		pUBLICIP = CloudServiceSettingsModel(utils.MapFromValue(PUBLICIPList[0]))
	}
	var qBUSINESS *models.CloudServiceSettings = nil
	QBUSINESSList := utils.InterfaceSliceFromValue(d["q_b_u_s_i_n_e_s_s"])
	if len(QBUSINESSList) > 0 { // len(nil) = 0
		qBUSINESS = CloudServiceSettingsModel(utils.MapFromValue(QBUSINESSList[0]))
	}
	var qUEUESTORAGE *models.CloudServiceSettings = nil
	QUEUESTORAGEList := utils.InterfaceSliceFromValue(d["q_u_e_u_e_s_t_o_r_a_g_e"])
	if len(QUEUESTORAGEList) > 0 { // len(nil) = 0
		qUEUESTORAGE = CloudServiceSettingsModel(utils.MapFromValue(QUEUESTORAGEList[0]))
	}
	var qUICKSIGHTDASHBOARDS *models.CloudServiceSettings = nil
	QUICKSIGHT_DASHBOARDSList := utils.InterfaceSliceFromValue(d["q_ui_c_k_s_i_g_h_t_d_a_s_h_b_o_a_r_d_s"])
	if len(QUICKSIGHT_DASHBOARDSList) > 0 { // len(nil) = 0
		qUICKSIGHTDASHBOARDS = CloudServiceSettingsModel(utils.MapFromValue(QUICKSIGHT_DASHBOARDSList[0]))
	}
	var qUICKSIGHTDATASETS *models.CloudServiceSettings = nil
	QUICKSIGHT_DATASETSList := utils.InterfaceSliceFromValue(d["q_ui_c_k_s_i_g_h_t_d_a_t_a_s_e_t_s"])
	if len(QUICKSIGHT_DATASETSList) > 0 { // len(nil) = 0
		qUICKSIGHTDATASETS = CloudServiceSettingsModel(utils.MapFromValue(QUICKSIGHT_DATASETSList[0]))
	}
	var rDS *models.CloudServiceSettings = nil
	RDSList := utils.InterfaceSliceFromValue(d["r_d_s"])
	if len(RDSList) > 0 { // len(nil) = 0
		rDS = CloudServiceSettingsModel(utils.MapFromValue(RDSList[0]))
	}
	var rECOVERYPROTECTEDITEMS *models.CloudServiceSettings = nil
	RECOVERYPROTECTEDITEMSList := utils.InterfaceSliceFromValue(d["r_e_c_o_v_e_r_y_p_r_o_t_e_c_t_e_d_i_t_e_m_s"])
	if len(RECOVERYPROTECTEDITEMSList) > 0 { // len(nil) = 0
		rECOVERYPROTECTEDITEMS = CloudServiceSettingsModel(utils.MapFromValue(RECOVERYPROTECTEDITEMSList[0]))
	}
	var rECOVERYSERVICES *models.CloudServiceSettings = nil
	RECOVERYSERVICESList := utils.InterfaceSliceFromValue(d["r_e_c_o_v_e_r_y_s_e_r_v_i_c_e_s"])
	if len(RECOVERYSERVICESList) > 0 { // len(nil) = 0
		rECOVERYSERVICES = CloudServiceSettingsModel(utils.MapFromValue(RECOVERYSERVICESList[0]))
	}
	var rEDISCACHE *models.CloudServiceSettings = nil
	REDISCACHEList := utils.InterfaceSliceFromValue(d["r_e_d_i_s_c_a_c_h_e"])
	if len(REDISCACHEList) > 0 { // len(nil) = 0
		rEDISCACHE = CloudServiceSettingsModel(utils.MapFromValue(REDISCACHEList[0]))
	}
	var rEDISCACHEENTERPRISE *models.CloudServiceSettings = nil
	REDISCACHEENTERPRISEList := utils.InterfaceSliceFromValue(d["r_e_d_i_s_c_a_c_h_e_e_n_t_e_r_p_r_i_s_e"])
	if len(REDISCACHEENTERPRISEList) > 0 { // len(nil) = 0
		rEDISCACHEENTERPRISE = CloudServiceSettingsModel(utils.MapFromValue(REDISCACHEENTERPRISEList[0]))
	}
	var rEDSHIFT *models.CloudServiceSettings = nil
	REDSHIFTList := utils.InterfaceSliceFromValue(d["r_e_d_s_h_i_f_t"])
	if len(REDSHIFTList) > 0 { // len(nil) = 0
		rEDSHIFT = CloudServiceSettingsModel(utils.MapFromValue(REDSHIFTList[0]))
	}
	var rEDSHIFTSERVERLESS *models.CloudServiceSettings = nil
	REDSHIFTSERVERLESSList := utils.InterfaceSliceFromValue(d["r_e_d_s_h_i_f_t_s_e_r_v_e_r_l_e_s_s"])
	if len(REDSHIFTSERVERLESSList) > 0 { // len(nil) = 0
		rEDSHIFTSERVERLESS = CloudServiceSettingsModel(utils.MapFromValue(REDSHIFTSERVERLESSList[0]))
	}
	var rEGIONALHTTPSLOADBALANCER *models.CloudServiceSettings = nil
	REGIONALHTTPSLOADBALANCERList := utils.InterfaceSliceFromValue(d["r_e_g_i_o_n_a_l_https_l_o_a_d_b_a_l_a_n_c_e_r"])
	if len(REGIONALHTTPSLOADBALANCERList) > 0 { // len(nil) = 0
		rEGIONALHTTPSLOADBALANCER = CloudServiceSettingsModel(utils.MapFromValue(REGIONALHTTPSLOADBALANCERList[0]))
	}
	var rEGIONALNETWORKLOADBALANCER *models.CloudServiceSettings = nil
	REGIONALNETWORKLOADBALANCERList := utils.InterfaceSliceFromValue(d["r_e_g_i_o_n_a_l_n_e_t_w_o_r_k_l_o_a_d_b_a_l_a_n_c_e_r"])
	if len(REGIONALNETWORKLOADBALANCERList) > 0 { // len(nil) = 0
		rEGIONALNETWORKLOADBALANCER = CloudServiceSettingsModel(utils.MapFromValue(REGIONALNETWORKLOADBALANCERList[0]))
	}
	var rELAYNAMESPACES *models.CloudServiceSettings = nil
	RELAYNAMESPACESList := utils.InterfaceSliceFromValue(d["r_e_l_a_y_n_a_m_e_s_p_a_c_e_s"])
	if len(RELAYNAMESPACESList) > 0 { // len(nil) = 0
		rELAYNAMESPACES = CloudServiceSettingsModel(utils.MapFromValue(RELAYNAMESPACESList[0]))
	}
	var rOUTE53 *models.CloudServiceSettings = nil
	ROUTE53List := utils.InterfaceSliceFromValue(d["r_o_u_t_e53"])
	if len(ROUTE53List) > 0 { // len(nil) = 0
		rOUTE53 = CloudServiceSettingsModel(utils.MapFromValue(ROUTE53List[0]))
	}
	var rOUTE53HOSTEDZONE *models.CloudServiceSettings = nil
	ROUTE53HOSTEDZONEList := utils.InterfaceSliceFromValue(d["r_o_u_t_e53_h_o_s_t_e_d_z_o_n_e"])
	if len(ROUTE53HOSTEDZONEList) > 0 { // len(nil) = 0
		rOUTE53HOSTEDZONE = CloudServiceSettingsModel(utils.MapFromValue(ROUTE53HOSTEDZONEList[0]))
	}
	var rOUTE53RESOLVER *models.CloudServiceSettings = nil
	ROUTE53RESOLVERList := utils.InterfaceSliceFromValue(d["r_o_u_t_e53_r_e_s_o_l_v_e_r"])
	if len(ROUTE53RESOLVERList) > 0 { // len(nil) = 0
		rOUTE53RESOLVER = CloudServiceSettingsModel(utils.MapFromValue(ROUTE53RESOLVERList[0]))
	}
	var s3 *models.CloudServiceSettings = nil
	S3List := utils.InterfaceSliceFromValue(d["s3"])
	if len(S3List) > 0 { // len(nil) = 0
		s3 = CloudServiceSettingsModel(utils.MapFromValue(S3List[0]))
	}
	var sAGEMAKER *models.CloudServiceSettings = nil
	SAGEMAKERList := utils.InterfaceSliceFromValue(d["s_a_g_e_m_a_k_e_r"])
	if len(SAGEMAKERList) > 0 { // len(nil) = 0
		sAGEMAKER = CloudServiceSettingsModel(utils.MapFromValue(SAGEMAKERList[0]))
	}
	var sERVICEBUS *models.CloudServiceSettings = nil
	SERVICEBUSList := utils.InterfaceSliceFromValue(d["s_e_r_v_i_c_e_b_u_s"])
	if len(SERVICEBUSList) > 0 { // len(nil) = 0
		sERVICEBUS = CloudServiceSettingsModel(utils.MapFromValue(SERVICEBUSList[0]))
	}
	var sERVICEFABRICMESH *models.CloudServiceSettings = nil
	SERVICEFABRICMESHList := utils.InterfaceSliceFromValue(d["s_e_r_v_i_c_e_f_a_b_r_i_c_m_e_s_h"])
	if len(SERVICEFABRICMESHList) > 0 { // len(nil) = 0
		sERVICEFABRICMESH = CloudServiceSettingsModel(utils.MapFromValue(SERVICEFABRICMESHList[0]))
	}
	var sES *models.CloudServiceSettings = nil
	SESList := utils.InterfaceSliceFromValue(d["s_e_s"])
	if len(SESList) > 0 { // len(nil) = 0
		sES = CloudServiceSettingsModel(utils.MapFromValue(SESList[0]))
	}
	var sIGNALR *models.CloudServiceSettings = nil
	SIGNALRList := utils.InterfaceSliceFromValue(d["s_i_g_n_a_l_r"])
	if len(SIGNALRList) > 0 { // len(nil) = 0
		sIGNALR = CloudServiceSettingsModel(utils.MapFromValue(SIGNALRList[0]))
	}
	var sNS *models.CloudServiceSettings = nil
	SNSList := utils.InterfaceSliceFromValue(d["s_n_s"])
	if len(SNSList) > 0 { // len(nil) = 0
		sNS = CloudServiceSettingsModel(utils.MapFromValue(SNSList[0]))
	}
	var sQLDATABASE *models.CloudServiceSettings = nil
	SQLDATABASEList := utils.InterfaceSliceFromValue(d["sql_d_a_t_a_b_a_s_e"])
	if len(SQLDATABASEList) > 0 { // len(nil) = 0
		sQLDATABASE = CloudServiceSettingsModel(utils.MapFromValue(SQLDATABASEList[0]))
	}
	var sQLELASTICPOOL *models.CloudServiceSettings = nil
	SQLELASTICPOOLList := utils.InterfaceSliceFromValue(d["sql_e_l_a_s_t_i_c_p_o_o_l"])
	if len(SQLELASTICPOOLList) > 0 { // len(nil) = 0
		sQLELASTICPOOL = CloudServiceSettingsModel(utils.MapFromValue(SQLELASTICPOOLList[0]))
	}
	var sQLMANAGEDINSTANCE *models.CloudServiceSettings = nil
	SQLMANAGEDINSTANCEList := utils.InterfaceSliceFromValue(d["sql_m_a_n_a_g_e_d_i_n_s_t_a_n_c_e"])
	if len(SQLMANAGEDINSTANCEList) > 0 { // len(nil) = 0
		sQLMANAGEDINSTANCE = CloudServiceSettingsModel(utils.MapFromValue(SQLMANAGEDINSTANCEList[0]))
	}
	var sQS *models.CloudServiceSettings = nil
	SQSList := utils.InterfaceSliceFromValue(d["s_q_s"])
	if len(SQSList) > 0 { // len(nil) = 0
		sQS = CloudServiceSettingsModel(utils.MapFromValue(SQSList[0]))
	}
	var sTEPFUNCTIONS *models.CloudServiceSettings = nil
	STEPFUNCTIONSList := utils.InterfaceSliceFromValue(d["s_t_e_p_f_u_n_c_t_i_o_n_s"])
	if len(STEPFUNCTIONSList) > 0 { // len(nil) = 0
		sTEPFUNCTIONS = CloudServiceSettingsModel(utils.MapFromValue(STEPFUNCTIONSList[0]))
	}
	var sTORAGEACCOUNT *models.CloudServiceSettings = nil
	STORAGEACCOUNTList := utils.InterfaceSliceFromValue(d["s_t_o_r_a_g_e_a_c_c_o_u_n_t"])
	if len(STORAGEACCOUNTList) > 0 { // len(nil) = 0
		sTORAGEACCOUNT = CloudServiceSettingsModel(utils.MapFromValue(STORAGEACCOUNTList[0]))
	}
	var sTREAMANALYTICS *models.CloudServiceSettings = nil
	STREAMANALYTICSList := utils.InterfaceSliceFromValue(d["s_t_r_e_a_m_a_n_a_l_y_t_i_c_s"])
	if len(STREAMANALYTICSList) > 0 { // len(nil) = 0
		sTREAMANALYTICS = CloudServiceSettingsModel(utils.MapFromValue(STREAMANALYTICSList[0]))
	}
	var sWFACTIVITY *models.CloudServiceSettings = nil
	SWFACTIVITYList := utils.InterfaceSliceFromValue(d["s_w_f_a_c_t_i_v_i_t_y"])
	if len(SWFACTIVITYList) > 0 { // len(nil) = 0
		sWFACTIVITY = CloudServiceSettingsModel(utils.MapFromValue(SWFACTIVITYList[0]))
	}
	var sWFWORKFLOW *models.CloudServiceSettings = nil
	SWFWORKFLOWList := utils.InterfaceSliceFromValue(d["s_w_f_w_o_r_k_f_l_o_w"])
	if len(SWFWORKFLOWList) > 0 { // len(nil) = 0
		sWFWORKFLOW = CloudServiceSettingsModel(utils.MapFromValue(SWFWORKFLOWList[0]))
	}
	var sYNAPSEWORKSPACES *models.CloudServiceSettings = nil
	SYNAPSEWORKSPACESList := utils.InterfaceSliceFromValue(d["s_y_n_a_p_s_e_w_o_r_k_s_p_a_c_e_s"])
	if len(SYNAPSEWORKSPACESList) > 0 { // len(nil) = 0
		sYNAPSEWORKSPACES = CloudServiceSettingsModel(utils.MapFromValue(SYNAPSEWORKSPACESList[0]))
	}
	var tABLESTORAGE *models.CloudServiceSettings = nil
	TABLESTORAGEList := utils.InterfaceSliceFromValue(d["t_a_b_l_e_s_t_o_r_a_g_e"])
	if len(TABLESTORAGEList) > 0 { // len(nil) = 0
		tABLESTORAGE = CloudServiceSettingsModel(utils.MapFromValue(TABLESTORAGEList[0]))
	}
	var tRAFFICMANAGER *models.CloudServiceSettings = nil
	TRAFFICMANAGERList := utils.InterfaceSliceFromValue(d["t_r_a_f_f_i_c_m_a_n_a_g_e_r"])
	if len(TRAFFICMANAGERList) > 0 { // len(nil) = 0
		tRAFFICMANAGER = CloudServiceSettingsModel(utils.MapFromValue(TRAFFICMANAGERList[0]))
	}
	var tRANSFER *models.CloudServiceSettings = nil
	TRANSFERList := utils.InterfaceSliceFromValue(d["t_r_a_n_s_f_e_r"])
	if len(TRANSFERList) > 0 { // len(nil) = 0
		tRANSFER = CloudServiceSettingsModel(utils.MapFromValue(TRANSFERList[0]))
	}
	var tRANSITGATEWAY *models.CloudServiceSettings = nil
	TRANSITGATEWAYList := utils.InterfaceSliceFromValue(d["t_r_a_n_s_i_t_g_a_t_e_w_a_y"])
	if len(TRANSITGATEWAYList) > 0 { // len(nil) = 0
		tRANSITGATEWAY = CloudServiceSettingsModel(utils.MapFromValue(TRANSITGATEWAYList[0]))
	}
	var tRANSITGATEWAYATTACHMENT *models.CloudServiceSettings = nil
	TRANSITGATEWAYATTACHMENTList := utils.InterfaceSliceFromValue(d["t_r_a_n_s_i_t_g_a_t_e_w_a_y_a_t_t_a_c_h_m_e_n_t"])
	if len(TRANSITGATEWAYATTACHMENTList) > 0 { // len(nil) = 0
		tRANSITGATEWAYATTACHMENT = CloudServiceSettingsModel(utils.MapFromValue(TRANSITGATEWAYATTACHMENTList[0]))
	}
	var vIRTUALDESKTOP *models.CloudServiceSettings = nil
	VIRTUALDESKTOPList := utils.InterfaceSliceFromValue(d["v_i_r_t_u_a_l_d_e_s_k_t_o_p"])
	if len(VIRTUALDESKTOPList) > 0 { // len(nil) = 0
		vIRTUALDESKTOP = CloudServiceSettingsModel(utils.MapFromValue(VIRTUALDESKTOPList[0]))
	}
	var vIRTUALHUBS *models.CloudServiceSettings = nil
	VIRTUALHUBSList := utils.InterfaceSliceFromValue(d["v_i_r_t_u_a_l_h_u_b_s"])
	if len(VIRTUALHUBSList) > 0 { // len(nil) = 0
		vIRTUALHUBS = CloudServiceSettingsModel(utils.MapFromValue(VIRTUALHUBSList[0]))
	}
	var vIRTUALMACHINE *models.CloudServiceSettings = nil
	VIRTUALMACHINEList := utils.InterfaceSliceFromValue(d["v_i_r_t_u_a_l_m_a_c_h_i_n_e"])
	if len(VIRTUALMACHINEList) > 0 { // len(nil) = 0
		vIRTUALMACHINE = CloudServiceSettingsModel(utils.MapFromValue(VIRTUALMACHINEList[0]))
	}
	var vIRTUALMACHINESCALESET *models.CloudServiceSettings = nil
	VIRTUALMACHINESCALESETList := utils.InterfaceSliceFromValue(d["v_i_r_t_u_a_l_m_a_c_h_i_n_e_s_c_a_l_e_s_e_t"])
	if len(VIRTUALMACHINESCALESETList) > 0 { // len(nil) = 0
		vIRTUALMACHINESCALESET = CloudServiceSettingsModel(utils.MapFromValue(VIRTUALMACHINESCALESETList[0]))
	}
	var vIRTUALMACHINESCALESETVM *models.CloudServiceSettings = nil
	VIRTUALMACHINESCALESETVMList := utils.InterfaceSliceFromValue(d["v_i_r_t_u_a_l_m_a_c_h_i_n_e_s_c_a_l_e_s_e_t_vm"])
	if len(VIRTUALMACHINESCALESETVMList) > 0 { // len(nil) = 0
		vIRTUALMACHINESCALESETVM = CloudServiceSettingsModel(utils.MapFromValue(VIRTUALMACHINESCALESETVMList[0]))
	}
	var vIRTUALNETWORKGATEWAY *models.CloudServiceSettings = nil
	VIRTUALNETWORKGATEWAYList := utils.InterfaceSliceFromValue(d["v_i_r_t_u_a_l_n_e_t_w_o_r_k_g_a_t_e_w_a_y"])
	if len(VIRTUALNETWORKGATEWAYList) > 0 { // len(nil) = 0
		vIRTUALNETWORKGATEWAY = CloudServiceSettingsModel(utils.MapFromValue(VIRTUALNETWORKGATEWAYList[0]))
	}
	var vIRTUALNETWORKS *models.CloudServiceSettings = nil
	VIRTUALNETWORKSList := utils.InterfaceSliceFromValue(d["v_i_r_t_u_a_l_n_e_t_w_o_r_k_s"])
	if len(VIRTUALNETWORKSList) > 0 { // len(nil) = 0
		vIRTUALNETWORKS = CloudServiceSettingsModel(utils.MapFromValue(VIRTUALNETWORKSList[0]))
	}
	var vPN *models.CloudServiceSettings = nil
	VPNList := utils.InterfaceSliceFromValue(d["v_p_n"])
	if len(VPNList) > 0 { // len(nil) = 0
		vPN = CloudServiceSettingsModel(utils.MapFromValue(VPNList[0]))
	}
	var vPNGATEWAY *models.CloudServiceSettings = nil
	VPNGATEWAYList := utils.InterfaceSliceFromValue(d["v_p_n_g_a_t_e_w_a_y"])
	if len(VPNGATEWAYList) > 0 { // len(nil) = 0
		vPNGATEWAY = CloudServiceSettingsModel(utils.MapFromValue(VPNGATEWAYList[0]))
	}
	var vPNGATEWAYS *models.CloudServiceSettings = nil
	VPNGATEWAYSList := utils.InterfaceSliceFromValue(d["v_p_n_g_a_t_e_w_a_y_s"])
	if len(VPNGATEWAYSList) > 0 { // len(nil) = 0
		vPNGATEWAYS = CloudServiceSettingsModel(utils.MapFromValue(VPNGATEWAYSList[0]))
	}
	var vPNHAGATEWAY *models.CloudServiceSettings = nil
	VPNHAGATEWAYList := utils.InterfaceSliceFromValue(d["v_p_n_h_a_g_a_t_e_w_a_y"])
	if len(VPNHAGATEWAYList) > 0 { // len(nil) = 0
		vPNHAGATEWAY = CloudServiceSettingsModel(utils.MapFromValue(VPNHAGATEWAYList[0]))
	}
	var wORKSPACE *models.CloudServiceSettings = nil
	WORKSPACEList := utils.InterfaceSliceFromValue(d["w_o_r_k_s_p_a_c_e"])
	if len(WORKSPACEList) > 0 { // len(nil) = 0
		wORKSPACE = CloudServiceSettingsModel(utils.MapFromValue(WORKSPACEList[0]))
	}
	var wORKSPACEDIRECTORY *models.CloudServiceSettings = nil
	WORKSPACEDIRECTORYList := utils.InterfaceSliceFromValue(d["w_o_r_k_s_p_a_c_e_d_i_r_e_c_t_o_r_y"])
	if len(WORKSPACEDIRECTORYList) > 0 { // len(nil) = 0
		wORKSPACEDIRECTORY = CloudServiceSettingsModel(utils.MapFromValue(WORKSPACEDIRECTORYList[0]))
	}
	
	return &models.CloudServices {
		ACM: aCM,
		AKSMANAGEDCLUSTER: aKSMANAGEDCLUSTER,
		ALARMS: aLARMS,
		ANALYSISSERVICE: aNALYSISSERVICE,
		APIGATEWAY: aPIGATEWAY,
		APIGATEWAYV2: aPIGATEWAYV2,
		APIMANAGEMENT: aPIMANAGEMENT,
		APPENGINE: aPPENGINE,
		APPLICATIONELB: aPPLICATIONELB,
		APPLICATIONGATEWAY: aPPLICATIONGATEWAY,
		APPLICATIONINSIGHTS: aPPLICATIONINSIGHTS,
		APPLICATIONMIGRATIONSERVICE: aPPLICATIONMIGRATIONSERVICE,
		APPSERVICE: aPPSERVICE,
		APPSERVICEENVIRONMENT: aPPSERVICEENVIRONMENT,
		APPSERVICEPLAN: aPPSERVICEPLAN,
		APPSTREAM: aPPSTREAM,
		ATHENA: aTHENA,
		AUTOMATIONACCOUNT: aUTOMATIONACCOUNT,
		AUTOSCALING: aUTOSCALING,
		BACKUP: bACKUP,
		BACKUPPROTECTEDITEMS: bACKUPPROTECTEDITEMS,
		BACKUPPROTECTEDRESOURCE: bACKUPPROTECTEDRESOURCE,
		BATCHACCOUNT: bATCHACCOUNT,
		BEDROCK: bEDROCK,
		BLOBSTORAGE: bLOBSTORAGE,
		BOTSERVICES: bOTSERVICES,
		CDNPROFILE: cDNPROFILE,
		CLOUDAIPLATFORM: cLOUDAIPLATFORM,
		CLOUDBIGTABLE: cLOUDBIGTABLE,
		CLOUDCOMPOSER: cLOUDCOMPOSER,
		CLOUDDATAFLOW: cLOUDDATAFLOW,
		CLOUDDATAPROC: cLOUDDATAPROC,
		CLOUDDLP: cLOUDDLP,
		CLOUDDNS: cLOUDDNS,
		CLOUDFILESTORE: cLOUDFILESTORE,
		CLOUDFIRESTORE: cLOUDFIRESTORE,
		CLOUDFRONT: cLOUDFRONT,
		CLOUDFUNCTION: cLOUDFUNCTION,
		CLOUDINTERCONNECT: cLOUDINTERCONNECT,
		CLOUDIOT: cLOUDIOT,
		CLOUDPUBSUB: cLOUDPUBSUB,
		CLOUDREDIS: cLOUDREDIS,
		CLOUDROUTER: cLOUDROUTER,
		CLOUDRUN: cLOUDRUN,
		CLOUDSEARCH: cLOUDSEARCH,
		CLOUDSPANNER: cLOUDSPANNER,
		CLOUDSQL: cLOUDSQL,
		CLOUDSTORAGE: cLOUDSTORAGE,
		CLOUDTASKS: cLOUDTASKS,
		CLOUDTPU: cLOUDTPU,
		CLOUDTRACE: cLOUDTRACE,
		CODEBUILD: cODEBUILD,
		COGNITIVESEARCH: cOGNITIVESEARCH,
		COGNITIVESERVICES: cOGNITIVESERVICES,
		COGNITO: cOGNITO,
		COMPUTEENGINE: cOMPUTEENGINE,
		COMPUTEENGINEAUTOSCALER: cOMPUTEENGINEAUTOSCALER,
		CONTAINERAPPS: cONTAINERAPPS,
		CONTAINERINSTANCE: cONTAINERINSTANCE,
		CONTAINERREGISTRY: cONTAINERREGISTRY,
		COSMOSDB: cOSMOSDB,
		DATABRICKS: dATABRICKS,
		DATAFACTORY: dATAFACTORY,
		DATALAKEANALYTICS: dATALAKEANALYTICS,
		DATALAKESTORE: dATALAKESTORE,
		DBCLUSTER: dBCLUSTER,
		DIRECTCONNECT: dIRECTCONNECT,
		DIRECTCONNECTVIRTUALINTERFACE: dIRECTCONNECTVIRTUALINTERFACE,
		DISKS: dISKS,
		DMSREPLICATION: dMSREPLICATION,
		DMSREPLICATIONTASKS: dMSREPLICATIONTASKS,
		DOCDB: dOCDB,
		DYNAMODB: dYNAMODB,
		EBS: eBS,
		EC2: eC2,
		ECR: eCR,
		ECS: eCS,
		EFS: eFS,
		EKS: eKS,
		ELASTICACHE: eLASTICACHE,
		ELASTICBEANSTALK: eLASTICBEANSTALK,
		ELASTICSEARCH: eLASTICSEARCH,
		ELASTICTRANSCODER: eLASTICTRANSCODER,
		ELB: eLB,
		EMR: eMR,
		EVENTBRIDGE: eVENTBRIDGE,
		EVENTGRID: eVENTGRID,
		EVENTHUB: eVENTHUB,
		EXPRESSROUTECIRCUIT: eXPRESSROUTECIRCUIT,
		FILESTORAGE: fILESTORAGE,
		FIREHOSE: fIREHOSE,
		FIREWALL: fIREWALL,
		FRONTDOORS: fRONTDOORS,
		FSX: fSX,
		FUNCTION: fUNCTION,
		GATEWAYELB: gATEWAYELB,
		GLOBALNETWORKS: gLOBALNETWORKS,
		GLUE: gLUE,
		HDINSIGHT: hDINSIGHT,
		HTTPSLOADBALANCER: hTTPSLOADBALANCER,
		INTERCONNECTATTACHMENT: iNTERCONNECTATTACHMENT,
		IOTHUB: iOTHUB,
		KEYVAULT: kEYVAULT,
		KINESIS: kINESIS,
		KINESISVIDEO: kINESISVIDEO,
		LAMBDA: lAMBDA,
		LOADBALANCERS: lOADBALANCERS,
		LOGANALYTICSWORKSPACES: lOGANALYTICSWORKSPACES,
		LOGICAPPS: lOGICAPPS,
		MANAGEDSERVICEFORMICROSOFTAD: mANAGEDSERVICEFORMICROSOFTAD,
		MARIADB: mARIADB,
		MEDIACONNECT: mEDIACONNECT,
		MEDIACONVERT: mEDIACONVERT,
		MEDIAPACKAGELIVE: mEDIAPACKAGELIVE,
		MEDIAPACKAGEVOD: mEDIAPACKAGEVOD,
		MEDIASTORE: mEDIASTORE,
		MEDIATAILOR: mEDIATAILOR,
		MLWORKSPACES: mLWORKSPACES,
		MQ: mQ,
		MSKBROKER: mSKBROKER,
		MSKCLUSTER: mSKCLUSTER,
		MYSQL: mYSQL,
		MYSQLFLEXIBLE: mYSQLFLEXIBLE,
		NATGATEWAY: nATGATEWAY,
		NATGATEWAYS: nATGATEWAYS,
		NETAPPPOOLS: nETAPPPOOLS,
		NETWORKELB: nETWORKELB,
		NETWORKINTERFACE: nETWORKINTERFACE,
		NETWORKLOADBALANCER: nETWORKLOADBALANCER,
		NOTIFICATIONHUBS: nOTIFICATIONHUBS,
		OCIAUTONOMOUSDATABASE: oCIAUTONOMOUSDATABASE,
		OCIBLOCKSTORAGE: oCIBLOCKSTORAGE,
		OCICOMPUTE: oCICOMPUTE,
		OCIDYNAMICROUTINGGATEWAY: oCIDYNAMICROUTINGGATEWAY,
		OCIFUNCTIONS: oCIFUNCTIONS,
		OCIOBJECTSTORAGE: oCIOBJECTSTORAGE,
		OCISITETOSITEVPN: oCISITETOSITEVPN,
		OPENAISERVICES: oPENAISERVICES,
		OPSWORKS: oPSWORKS,
		POSTGRESQL: pOSTGRESQL,
		POSTGRESQLCITUS: pOSTGRESQLCITUS,
		POSTGRESQLFLEXIBLE: pOSTGRESQLFLEXIBLE,
		POWERBIEMBEDDED: pOWERBIEMBEDDED,
		PRIVATELINKENDPOINTS: pRIVATELINKENDPOINTS,
		PRIVATELINKSERVICES: pRIVATELINKSERVICES,
		PUBLICIP: pUBLICIP,
		QBUSINESS: qBUSINESS,
		QUEUESTORAGE: qUEUESTORAGE,
		QUICKSIGHTDASHBOARDS: qUICKSIGHTDASHBOARDS,
		QUICKSIGHTDATASETS: qUICKSIGHTDATASETS,
		RDS: rDS,
		RECOVERYPROTECTEDITEMS: rECOVERYPROTECTEDITEMS,
		RECOVERYSERVICES: rECOVERYSERVICES,
		REDISCACHE: rEDISCACHE,
		REDISCACHEENTERPRISE: rEDISCACHEENTERPRISE,
		REDSHIFT: rEDSHIFT,
		REDSHIFTSERVERLESS: rEDSHIFTSERVERLESS,
		REGIONALHTTPSLOADBALANCER: rEGIONALHTTPSLOADBALANCER,
		REGIONALNETWORKLOADBALANCER: rEGIONALNETWORKLOADBALANCER,
		RELAYNAMESPACES: rELAYNAMESPACES,
		ROUTE53: rOUTE53,
		ROUTE53HOSTEDZONE: rOUTE53HOSTEDZONE,
		ROUTE53RESOLVER: rOUTE53RESOLVER,
		S3: s3,
		SAGEMAKER: sAGEMAKER,
		SERVICEBUS: sERVICEBUS,
		SERVICEFABRICMESH: sERVICEFABRICMESH,
		SES: sES,
		SIGNALR: sIGNALR,
		SNS: sNS,
		SQLDATABASE: sQLDATABASE,
		SQLELASTICPOOL: sQLELASTICPOOL,
		SQLMANAGEDINSTANCE: sQLMANAGEDINSTANCE,
		SQS: sQS,
		STEPFUNCTIONS: sTEPFUNCTIONS,
		STORAGEACCOUNT: sTORAGEACCOUNT,
		STREAMANALYTICS: sTREAMANALYTICS,
		SWFACTIVITY: sWFACTIVITY,
		SWFWORKFLOW: sWFWORKFLOW,
		SYNAPSEWORKSPACES: sYNAPSEWORKSPACES,
		TABLESTORAGE: tABLESTORAGE,
		TRAFFICMANAGER: tRAFFICMANAGER,
		TRANSFER: tRANSFER,
		TRANSITGATEWAY: tRANSITGATEWAY,
		TRANSITGATEWAYATTACHMENT: tRANSITGATEWAYATTACHMENT,
		VIRTUALDESKTOP: vIRTUALDESKTOP,
		VIRTUALHUBS: vIRTUALHUBS,
		VIRTUALMACHINE: vIRTUALMACHINE,
		VIRTUALMACHINESCALESET: vIRTUALMACHINESCALESET,
		VIRTUALMACHINESCALESETVM: vIRTUALMACHINESCALESETVM,
		VIRTUALNETWORKGATEWAY: vIRTUALNETWORKGATEWAY,
		VIRTUALNETWORKS: vIRTUALNETWORKS,
		VPN: vPN,
		VPNGATEWAY: vPNGATEWAY,
		VPNGATEWAYS: vPNGATEWAYS,
		VPNHAGATEWAY: vPNHAGATEWAY,
		WORKSPACE: wORKSPACE,
		WORKSPACEDIRECTORY: wORKSPACEDIRECTORY,
	}
}

func GetCloudServicesPropertyFields() (t []string) {
	return []string{
		"a_c_m",
		"a_k_s_m_a_n_a_g_e_d_c_l_u_s_t_e_r",
		"a_l_a_r_m_s",
		"a_n_a_l_y_s_i_s_s_e_r_v_i_c_e",
		"api_g_a_t_e_w_a_y",
		"api_g_a_t_e_w_a_y_v2",
		"api_m_a_n_a_g_e_m_e_n_t",
		"a_p_p_e_n_g_i_n_e",
		"a_p_p_l_i_c_a_t_i_o_n_e_l_b",
		"a_p_p_l_i_c_a_t_i_o_n_g_a_t_e_w_a_y",
		"a_p_p_l_i_c_a_t_i_o_n_i_n_s_i_g_h_t_s",
		"a_p_p_l_i_c_a_t_i_o_n_m_i_g_r_a_t_i_o_n_s_e_r_v_i_c_e",
		"a_p_p_s_e_r_v_i_c_e",
		"a_p_p_s_e_r_v_i_c_e_e_n_v_i_r_o_n_m_e_n_t",
		"a_p_p_s_e_r_v_i_c_e_p_l_a_n",
		"a_p_p_s_t_r_e_a_m",
		"a_t_h_e_n_a",
		"a_u_t_o_m_a_t_i_o_n_a_c_c_o_u_n_t",
		"a_u_t_o_s_c_a_l_i_n_g",
		"b_a_c_k_u_p",
		"b_a_c_k_u_p_p_r_o_t_e_c_t_e_d_i_t_e_m_s",
		"b_a_c_k_u_p_p_r_o_t_e_c_t_e_d_r_e_s_o_u_r_c_e",
		"b_a_t_c_h_a_c_c_o_u_n_t",
		"b_e_d_r_o_c_k",
		"b_l_o_b_s_t_o_r_a_g_e",
		"b_o_t_s_e_r_v_i_c_e_s",
		"c_d_n_p_r_o_f_i_l_e",
		"c_l_o_u_d_a_ip_l_a_t_f_o_r_m",
		"c_l_o_u_d_b_i_g_t_a_b_l_e",
		"c_l_o_u_d_c_o_m_p_o_s_e_r",
		"c_l_o_u_d_d_a_t_a_f_l_o_w",
		"c_l_o_u_d_d_a_t_a_p_r_o_c",
		"c_l_o_u_d_d_l_p",
		"c_l_o_u_d_dns",
		"c_l_o_u_d_f_i_l_e_s_t_o_r_e",
		"c_l_o_u_d_f_i_r_e_s_t_o_r_e",
		"c_l_o_u_d_f_r_o_n_t",
		"c_l_o_u_d_f_u_n_c_t_i_o_n",
		"c_l_o_u_d_i_n_t_e_r_c_o_n_n_e_c_t",
		"c_l_o_u_d_i_o_t",
		"c_l_o_udp_u_b_s_u_b",
		"c_l_o_u_d_r_e_d_i_s",
		"c_l_o_u_d_r_o_u_t_e_r",
		"c_l_o_u_d_r_u_n",
		"c_l_o_u_d_s_e_a_r_c_h",
		"c_l_o_u_d_s_p_a_n_n_e_r",
		"c_l_o_u_d_sql",
		"c_l_o_u_d_s_t_o_r_a_g_e",
		"c_l_o_u_d_t_a_s_k_s",
		"c_l_o_u_d_t_p_u",
		"c_l_o_u_d_t_r_a_c_e",
		"c_o_d_e_b_ui_l_d",
		"c_o_g_n_i_t_i_v_e_s_e_a_r_c_h",
		"c_o_g_n_i_t_i_v_e_s_e_r_v_i_c_e_s",
		"c_o_g_n_i_t_o",
		"c_o_m_p_u_t_e_e_n_g_i_n_e",
		"c_o_m_p_u_t_e_e_n_g_i_n_e_a_u_t_o_s_c_a_l_e_r",
		"c_o_n_t_a_i_n_e_r_a_p_p_s",
		"c_o_n_t_a_i_n_e_r_i_n_s_t_a_n_c_e",
		"c_o_n_t_a_i_n_e_r_r_e_g_i_s_t_r_y",
		"c_o_s_m_o_s_d_b",
		"d_a_t_a_b_r_i_c_k_s",
		"d_a_t_a_f_a_c_t_o_r_y",
		"d_a_t_a_l_a_k_e_a_n_a_l_y_t_i_c_s",
		"d_a_t_a_l_a_k_e_s_t_o_r_e",
		"d_b_c_l_u_s_t_e_r",
		"d_i_r_e_c_t_c_o_n_n_e_c_t",
		"d_i_r_e_c_t_c_o_n_n_e_c_t_v_i_r_t_u_a_l_i_n_t_e_r_f_a_c_e",
		"d_i_s_k_s",
		"d_m_s_r_e_p_l_i_c_a_t_i_o_n",
		"d_m_s_r_e_p_l_i_c_a_t_i_o_n_t_a_s_k_s",
		"d_o_c_d_b",
		"d_y_n_a_m_o_d_b",
		"e_b_s",
		"e_c2",
		"e_c_r",
		"e_c_s",
		"e_f_s",
		"e_k_s",
		"e_l_a_s_t_i_c_a_c_h_e",
		"e_l_a_s_t_i_c_b_e_a_n_s_t_a_l_k",
		"e_l_a_s_t_i_c_s_e_a_r_c_h",
		"e_l_a_s_t_i_c_t_r_a_n_s_c_o_d_e_r",
		"e_l_b",
		"e_m_r",
		"e_v_e_n_t_b_r_id_g_e",
		"e_v_e_n_t_g_r_id",
		"e_v_e_n_t_h_u_b",
		"e_x_p_r_e_s_s_r_o_u_t_e_c_i_r_c_ui_t",
		"f_i_l_e_s_t_o_r_a_g_e",
		"f_i_r_e_h_o_s_e",
		"f_i_r_e_w_a_l_l",
		"f_r_o_n_t_d_o_o_r_s",
		"f_s_x",
		"f_u_n_c_t_i_o_n",
		"g_a_t_e_w_a_y_e_l_b",
		"g_l_o_b_a_l_n_e_t_w_o_r_k_s",
		"g_l_u_e",
		"h_d_i_n_s_i_g_h_t",
		"https_l_o_a_d_b_a_l_a_n_c_e_r",
		"i_n_t_e_r_c_o_n_n_e_c_t_a_t_t_a_c_h_m_e_n_t",
		"i_o_t_h_u_b",
		"k_e_y_v_a_u_l_t",
		"k_i_n_e_s_i_s",
		"k_i_n_e_s_i_s_v_id_e_o",
		"l_a_m_b_d_a",
		"l_o_a_d_b_a_l_a_n_c_e_r_s",
		"l_o_g_a_n_a_l_y_t_i_c_s_w_o_r_k_s_p_a_c_e_s",
		"l_o_g_i_c_a_p_p_s",
		"m_a_n_a_g_e_d_s_e_r_v_i_c_e_f_o_r_m_i_c_r_o_s_o_f_t_a_d",
		"m_a_r_i_a_d_b",
		"m_e_d_i_a_c_o_n_n_e_c_t",
		"m_e_d_i_a_c_o_n_v_e_r_t",
		"m_e_d_i_a_p_a_c_k_a_g_e_l_i_v_e",
		"m_e_d_i_a_p_a_c_k_a_g_e_v_o_d",
		"m_e_d_i_a_s_t_o_r_e",
		"m_e_d_i_a_t_a_i_l_o_r",
		"m_l_w_o_r_k_s_p_a_c_e_s",
		"m_q",
		"m_s_k_b_r_o_k_e_r",
		"m_s_k_c_l_u_s_t_e_r",
		"m_y_sql",
		"m_y_sql_f_l_e_x_i_b_l_e",
		"n_a_t_g_a_t_e_w_a_y",
		"n_a_t_g_a_t_e_w_a_y_s",
		"n_e_t_a_p_p_p_o_o_l_s",
		"n_e_t_w_o_r_k_e_l_b",
		"n_e_t_w_o_r_k_i_n_t_e_r_f_a_c_e",
		"n_e_t_w_o_r_k_l_o_a_d_b_a_l_a_n_c_e_r",
		"n_o_t_i_f_i_c_a_t_i_o_n_h_u_b_s",
		"o_c_i_a_u_t_o_n_o_m_o_u_s_d_a_t_a_b_a_s_e",
		"o_c_i_b_l_o_c_k_s_t_o_r_a_g_e",
		"o_c_i_c_o_m_p_u_t_e",
		"o_c_id_y_n_a_m_i_c_r_o_u_t_i_n_g_g_a_t_e_w_a_y",
		"o_c_i_f_u_n_c_t_i_o_n_s",
		"o_c_i_o_b_j_e_c_t_s_t_o_r_a_g_e",
		"o_c_i_s_i_t_e_t_o_s_i_t_e_v_p_n",
		"o_p_e_n_a_i_s_e_r_v_i_c_e_s",
		"o_p_s_w_o_r_k_s",
		"p_o_s_t_g_r_e_sql",
		"p_o_s_t_g_r_e_sql_c_i_t_u_s",
		"p_o_s_t_g_r_e_sql_f_l_e_x_i_b_l_e",
		"p_o_w_e_r_b_i_e_m_b_e_d_d_e_d",
		"p_r_i_v_a_t_e_l_i_n_k_e_n_d_p_o_i_n_t_s",
		"p_r_i_v_a_t_e_l_i_n_k_s_e_r_v_i_c_e_s",
		"p_u_b_l_i_c_ip",
		"q_b_u_s_i_n_e_s_s",
		"q_u_e_u_e_s_t_o_r_a_g_e",
		"q_ui_c_k_s_i_g_h_t_d_a_s_h_b_o_a_r_d_s",
		"q_ui_c_k_s_i_g_h_t_d_a_t_a_s_e_t_s",
		"r_d_s",
		"r_e_c_o_v_e_r_y_p_r_o_t_e_c_t_e_d_i_t_e_m_s",
		"r_e_c_o_v_e_r_y_s_e_r_v_i_c_e_s",
		"r_e_d_i_s_c_a_c_h_e",
		"r_e_d_i_s_c_a_c_h_e_e_n_t_e_r_p_r_i_s_e",
		"r_e_d_s_h_i_f_t",
		"r_e_d_s_h_i_f_t_s_e_r_v_e_r_l_e_s_s",
		"r_e_g_i_o_n_a_l_https_l_o_a_d_b_a_l_a_n_c_e_r",
		"r_e_g_i_o_n_a_l_n_e_t_w_o_r_k_l_o_a_d_b_a_l_a_n_c_e_r",
		"r_e_l_a_y_n_a_m_e_s_p_a_c_e_s",
		"r_o_u_t_e53",
		"r_o_u_t_e53_h_o_s_t_e_d_z_o_n_e",
		"r_o_u_t_e53_r_e_s_o_l_v_e_r",
		"s3",
		"s_a_g_e_m_a_k_e_r",
		"s_e_r_v_i_c_e_b_u_s",
		"s_e_r_v_i_c_e_f_a_b_r_i_c_m_e_s_h",
		"s_e_s",
		"s_i_g_n_a_l_r",
		"s_n_s",
		"sql_d_a_t_a_b_a_s_e",
		"sql_e_l_a_s_t_i_c_p_o_o_l",
		"sql_m_a_n_a_g_e_d_i_n_s_t_a_n_c_e",
		"s_q_s",
		"s_t_e_p_f_u_n_c_t_i_o_n_s",
		"s_t_o_r_a_g_e_a_c_c_o_u_n_t",
		"s_t_r_e_a_m_a_n_a_l_y_t_i_c_s",
		"s_w_f_a_c_t_i_v_i_t_y",
		"s_w_f_w_o_r_k_f_l_o_w",
		"s_y_n_a_p_s_e_w_o_r_k_s_p_a_c_e_s",
		"t_a_b_l_e_s_t_o_r_a_g_e",
		"t_r_a_f_f_i_c_m_a_n_a_g_e_r",
		"t_r_a_n_s_f_e_r",
		"t_r_a_n_s_i_t_g_a_t_e_w_a_y",
		"t_r_a_n_s_i_t_g_a_t_e_w_a_y_a_t_t_a_c_h_m_e_n_t",
		"v_i_r_t_u_a_l_d_e_s_k_t_o_p",
		"v_i_r_t_u_a_l_h_u_b_s",
		"v_i_r_t_u_a_l_m_a_c_h_i_n_e",
		"v_i_r_t_u_a_l_m_a_c_h_i_n_e_s_c_a_l_e_s_e_t",
		"v_i_r_t_u_a_l_m_a_c_h_i_n_e_s_c_a_l_e_s_e_t_vm",
		"v_i_r_t_u_a_l_n_e_t_w_o_r_k_g_a_t_e_w_a_y",
		"v_i_r_t_u_a_l_n_e_t_w_o_r_k_s",
		"v_p_n",
		"v_p_n_g_a_t_e_w_a_y",
		"v_p_n_g_a_t_e_w_a_y_s",
		"v_p_n_h_a_g_a_t_e_w_a_y",
		"w_o_r_k_s_p_a_c_e",
		"w_o_r_k_s_p_a_c_e_d_i_r_e_c_t_o_r_y",
	}
}
package handler

import "testing"

func TestIsOverlayOrPhotoboothFilter(t *testing.T) {
	yes := []string{
		"b1s_locketvip_shinchan_neon",
		"b1s_locketvip_hello_kitty_hearts_pink",
		"b1s_locketvip_my_melody_plaid_hearts",
		"b1s_locketvip_detective_conan",
		"frame_berry_days",
		"khung_shinchan_x",
		"pb_holo_4cut",
		"cmt_locket",
		"sticker_trend_tic_toc",
		"photobooth_4cut",
		"photobooth_cute",
	}
	no := []string{
		"",
		"looks_maxxing",
		"influencer",
		"stk_rose_flower",
		"disco_lights",
	}
	for _, id := range yes {
		if !IsOverlayOrPhotoboothFilter(id) {
			t.Errorf("expected overlay: %q", id)
		}
	}
	for _, id := range no {
		if IsOverlayOrPhotoboothFilter(id) {
			t.Errorf("expected NOT overlay: %q", id)
		}
	}
}

func TestIsMultiShotPhotobooth(t *testing.T) {
	multi := []string{"photobooth_4cut", "photobooth_cute", "photoboot", "pb_ripped_paper_4cut", "pb_4cut_tet", "pb_khung4_shin1"}
	single := []string{"", "pb_single_denim_ripped", "pb_khung1_sample", "frame_tet_1", "khung_shin_chan", "b1s_locketvip_doraemon", "ai_golden_hour"}
	for _, id := range multi {
		if !IsMultiShotPhotobooth(id) {
			t.Errorf("expected multi-shot photobooth: %q", id)
		}
	}
	for _, id := range single {
		if IsMultiShotPhotobooth(id) {
			t.Errorf("expected NOT multi-shot photobooth: %q", id)
		}
	}
}

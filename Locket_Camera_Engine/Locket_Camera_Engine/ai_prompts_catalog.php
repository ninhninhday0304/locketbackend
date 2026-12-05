<?php
/**
 * Auto-curated AI Filter Prompt Catalog (74 prompts across 21 categories from 224 TikTok/Locket prompts + base Looks/Dazz).
 */

$FILTER_SYSTEM_PREFIX = "Edit the provided image as a photorealistic image-to-image transformation. Preserve the exact same person and facial identity: face shape, bone structure, eyes, eye spacing, eyebrows, nose, lips, ears, skin tone, age, expression, hairstyle, body proportions, pose, hand anatomy, clothing silhouette, camera angle, lens perspective, framing and crop. Preserve all visible context unless the prompt explicitly requests a contextual change. Do not beautify, reshape, de-age, gender-swap or replace the subject. Keep physically plausible materials, reflections, shadows, depth, scale and occlusion. Match the new effect to the existing environment, spatial geometry, ambient light direction, exposure, color temperature, depth of field and image noise so the result looks like an authentic photograph captured in one shot. ";

$FILTER_PROMPTS_MAP = [
    // Base Locket Looks
    'glow' => 'Add subtle dewy skin luminosity and warm soft studio rim highlight while keeping facial texture realistic.',
    'contour' => 'Add balanced natural cheekbone and jawline shadow definition matching ambient light without altering facial structure.',
    'bronzer' => 'Apply subtle sun-kissed warm golden tan tone across cheeks and bridge of nose naturally.',
    'freckles' => 'Add delicate realistic natural freckles across the nose bridge and upper cheeks blending smoothly with skin texture.',
    // Curated 74 AI Filter Prompts
    "ai_natural_window" => "Add soft directional daylight from the nearest plausible window, with gentle facial modeling, realistic shadow falloff and neutral white balance. Keep the room, weather and time of day consistent with the original image.",
    "natural-window" => "Add soft directional daylight from the nearest plausible window, with gentle facial modeling, realistic shadow falloff and neutral white balance. Keep the room, weather and time of day consistent with the original image.",
    "ai_golden_hour" => "Shift the scene to believable late-afternoon golden hour. Add warm low-angle sunlight from one consistent direction, long soft shadows, subtle rim light and natural atmospheric warmth without changing the location.",
    "golden-hour" => "Shift the scene to believable late-afternoon golden hour. Add warm low-angle sunlight from one consistent direction, long soft shadows, subtle rim light and natural atmospheric warmth without changing the location.",
    "ai_blue_hour" => "Render the same scene during blue hour with cool ambient skylight, restrained warm practical lights and realistic low-light exposure. Preserve local architecture, weather, subject placement and all objects.",
    "blue-hour" => "Render the same scene during blue hour with cool ambient skylight, restrained warm practical lights and realistic low-light exposure. Preserve local architecture, weather, subject placement and all objects.",
    "ai_studio_neutral" => "Apply premium neutral studio portrait lighting that could physically exist in the current space: large soft key, mild fill and subtle separation light. Preserve the original background and avoid artificial skin smoothing.",
    "studio-neutral" => "Apply premium neutral studio portrait lighting that could physically exist in the current space: large soft key, mild fill and subtle separation light. Preserve the original background and avoid artificial skin smoothing.",
    "ai_city_neon_rain" => "Transform the background into a believable nearby city street after rain, with wet asphalt reflections, restrained neon signage and mixed cool-warm night lighting. Match reflections and shadows to the subject.",
    "city-neon-rain" => "Transform the background into a believable nearby city street after rain, with wet asphalt reflections, restrained neon signage and mixed cool-warm night lighting. Match reflections and shadows to the subject.",
    "ai_night_market" => "Place the subject naturally in a lively Southeast Asian night market with food stalls, practical bulbs, light smoke and realistic crowd depth. Preserve pose and clothing; use warm key light plus cool ambient fill.",
    "night-market" => "Place the subject naturally in a lively Southeast Asian night market with food stalls, practical bulbs, light smoke and realistic crowd depth. Preserve pose and clothing; use warm key light plus cool ambient fill.",
    "ai_rooftop_night" => "Move the scene to a realistic city rooftop at night with distant skyline bokeh, light wind and cool ambient sky. Use a plausible warm nearby practical light to illuminate the subject.",
    "rooftop-night" => "Move the scene to a realistic city rooftop at night with distant skyline bokeh, light wind and cool ambient sky. Use a plausible warm nearby practical light to illuminate the subject.",
    "ai_convenience_store" => "Place the subject outside a real convenience store at night, with fluorescent interior light, glass reflections and ordinary street detail. Keep branding indistinct and make lighting physically consistent.",
    "convenience-store" => "Place the subject outside a real convenience store at night, with fluorescent interior light, glass reflections and ordinary street detail. Keep branding indistinct and make lighting physically consistent.",
    "ai_spring_garden" => "Place the subject in a believable spring garden with fresh foliage, small seasonal blossoms and soft morning light. Keep plant scale natural and use realistic background depth without covering the subject.",
    "spring-garden" => "Place the subject in a believable spring garden with fresh foliage, small seasonal blossoms and soft morning light. Keep plant scale natural and use realistic background depth without covering the subject.",
    "ai_summer_coast" => "Move the scene to a real summer coastline with bright but controlled daylight, pale sky haze, natural sea reflections and a gentle breeze. Match sun direction, skin highlights and ground shadows.",
    "summer-coast" => "Move the scene to a real summer coastline with bright but controlled daylight, pale sky haze, natural sea reflections and a gentle breeze. Match sun direction, skin highlights and ground shadows.",
    "ai_winter_snow" => "Create a realistic winter environment with light snowfall, cold diffuse daylight, visible snow accumulation and subtle breath only if appropriate. Keep skin tone natural and shadows consistent.",
    "winter-snow" => "Create a realistic winter environment with light snowfall, cold diffuse daylight, visible snow accumulation and subtle breath only if appropriate. Keep skin tone natural and shadows consistent.",
    "ai_morning_fog" => "Add natural early-morning fog that increases with distance, preserving sharp foreground facial detail and realistic atmospheric perspective. Use cool ambient light with a faint warm horizon.",
    "morning-fog" => "Add natural early-morning fog that increases with distance, preserving sharp foreground facial detail and realistic atmospheric perspective. Use cool ambient light with a faint warm horizon.",
    "ai_highlands" => "Place the subject at a real misty highland viewpoint with layered mountains, low clouds and cool diffuse daylight. Preserve realistic scale and prevent the background from looking like a painted backdrop.",
    "highlands" => "Place the subject at a real misty highland viewpoint with layered mountains, low clouds and cool diffuse daylight. Preserve realistic scale and prevent the background from looking like a painted backdrop.",
    "ai_pine_forest" => "Place the subject in a natural pine forest with vertical trunks, soft ground cover and directional sunlight filtered through the canopy. Match dappled light accurately across the subject.",
    "pine-forest" => "Place the subject in a natural pine forest with vertical trunks, soft ground cover and directional sunlight filtered through the canopy. Match dappled light accurately across the subject.",
    "ai_desert_dusk" => "Place the subject in a plausible desert at dusk with textured sand, distant dunes, warm horizon light and cool open-sky fill. Maintain correct footprints, shadows and atmospheric scale.",
    "desert-dusk" => "Place the subject in a plausible desert at dusk with textured sand, distant dunes, warm horizon light and cool open-sky fill. Maintain correct footprints, shadows and atmospheric scale.",
    "ai_rice_field" => "Place the subject beside a real rice field with layered green rows, subtle water reflections and warm late-afternoon light. Keep regional details respectful and physically accurate.",
    "rice-field" => "Place the subject beside a real rice field with layered green rows, subtle water reflections and warm late-afternoon light. Keep regional details respectful and physically accurate.",
    "ai_polaroid_90s" => "Apply an authentic 1990s instant-film look with slightly warm color, gentle flash, soft optical detail and believable chemical variation. Do not add a paper border or change scene content.",
    "polaroid-90s" => "Apply an authentic 1990s instant-film look with slightly warm color, gentle flash, soft optical detail and believable chemical variation. Do not add a paper border or change scene content.",
    "ai_y2k_digital" => "Render the photo like an early-2000s compact digital camera: small-sensor flash, mild highlight clipping, realistic chroma noise and cool auto white balance, without distorting the face.",
    "y2k-digital" => "Render the photo like an early-2000s compact digital camera: small-sensor flash, mild highlight clipping, realistic chroma noise and cool auto white balance, without distorting the face.",
    "ai_vhs_still" => "Create a restrained VHS-era video still with authentic analog softness, slight color bleed and subtle scan noise. Keep the image readable and avoid heavy glitches across the face.",
    "vhs-still" => "Create a restrained VHS-era video still with authentic analog softness, slight color bleed and subtle scan noise. Keep the image readable and avoid heavy glitches across the face.",
    "ai_fashion_magazine" => "Apply a premium fashion-editorial finish using the existing location: precise color, sculpted but plausible light and controlled background separation. Preserve clothing design and exact body proportions.",
    "fashion-magazine" => "Apply a premium fashion-editorial finish using the existing location: precise color, sculpted but plausible light and controlled background separation. Preserve clothing design and exact body proportions.",
    "ai_zinegeist" => "Apply a tactile analog zine mood using subtle photocopy texture, paper grain and restrained hand-cut collage accents only around the outer background. Keep the face and body fully photographic and unobstructed.",
    "zinegeist" => "Apply a tactile analog zine mood using subtle photocopy texture, paper grain and restrained hand-cut collage accents only around the outer background. Keep the face and body fully photographic and unobstructed.",
    "ai_cool_blue" => "Apply a sophisticated icy-blue visual atmosphere with cool daylight, frosted reflective accents and restrained glacier tones. Maintain natural skin color through believable mixed lighting.",
    "cool-blue" => "Apply a sophisticated icy-blue visual atmosphere with cool daylight, frosted reflective accents and restrained glacier tones. Maintain natural skin color through believable mixed lighting.",
    "ai_glitchy_glam" => "Create polished beauty-editorial lighting with a few intentional digital chromatic offsets confined to distant highlights and background edges. Keep the face, eyes and body free of glitches.",
    "glitchy-glam" => "Create polished beauty-editorial lighting with a few intentional digital chromatic offsets confined to distant highlights and background edges. Keep the face, eyes and body free of glitches.",
    "ai_vamp_romantic" => "Create an elegant dark-romantic evening atmosphere with deep burgundy, black velvet and candlelit warmth. Preserve the person’s real face and clothing; avoid vampire anatomy, fangs or fantasy skin.",
    "vamp-romantic" => "Create an elegant dark-romantic evening atmosphere with deep burgundy, black velvet and candlelit warmth. Preserve the person’s real face and clothing; avoid vampire anatomy, fangs or fantasy skin.",
    "ai_extra_celestial" => "Create a photorealistic near-future setting with opalescent surfaces, subtle lunar reflections and soft sci-fi architecture. Keep all effects physically plausible and avoid alien facial changes.",
    "extra-celestial" => "Create a photorealistic near-future setting with opalescent surfaces, subtle lunar reflections and soft sci-fi architecture. Keep all effects physically plausible and avoid alien facial changes.",
    "ai_poetcore" => "Place the subject in a lived-in literary setting with vintage books, a fountain pen, worn wood and soft north-window light. Keep the environment intimate, realistic and spatially coherent.",
    "poetcore" => "Place the subject in a lived-in literary setting with vintage books, a fountain pen, worn wood and soft north-window light. Keep the environment intimate, realistic and spatially coherent.",
    "ai_birthday_home" => "Create a believable intimate home birthday setting with a modest cake, warm string lights and a few balloons placed behind the subject. Preserve real room geometry and natural candid lighting.",
    "birthday-home" => "Create a believable intimate home birthday setting with a modest cake, warm string lights and a few balloons placed behind the subject. Preserve real room geometry and natural candid lighting.",
    "ai_lunar_new_year" => "Create a respectful contemporary Vietnamese Lunar New Year setting with restrained red-gold décor, apricot or peach blossoms and warm family-home lighting. Preserve the subject’s real identity and outfit.",
    "lunar-new-year" => "Create a respectful contemporary Vietnamese Lunar New Year setting with restrained red-gold décor, apricot or peach blossoms and warm family-home lighting. Preserve the subject’s real identity and outfit.",
    "ai_christmas_home" => "Create a believable cozy Christmas interior with a naturally lit tree, warm practical lamps and subtle winter ambience outside. Preserve the room perspective and avoid excessive decorations.",
    "christmas-home" => "Create a believable cozy Christmas interior with a naturally lit tree, warm practical lamps and subtle winter ambience outside. Preserve the room perspective and avoid excessive decorations.",
    "ai_valentine_evening" => "Create an understated romantic evening environment with warm restaurant or café light, a few deep-red floral accents and realistic background bokeh. Keep the result mature and natural.",
    "valentine-evening" => "Create an understated romantic evening environment with warm restaurant or café light, a few deep-red floral accents and realistic background bokeh. Keep the result mature and natural.",
    "ai_enchanted_forest" => "Create a photorealistic forest with subtle bioluminescent plants and moonlit mist, grounded in real botany and physical lighting. Keep fantasy elements behind and around the unchanged subject.",
    "enchanted-forest" => "Create a photorealistic forest with subtle bioluminescent plants and moonlit mist, grounded in real botany and physical lighting. Keep fantasy elements behind and around the unchanged subject.",
    "ai_moonlit_castle" => "Place the subject at a realistic stone-castle courtyard under moonlight with warm torch fill, accurate masonry and atmospheric depth. Avoid costumes, crowns and facial alteration.",
    "moonlit-castle" => "Place the subject at a realistic stone-castle courtyard under moonlight with warm torch fill, accurate masonry and atmospheric depth. Avoid costumes, crowns and facial alteration.",
    "ai_space_station" => "Place the subject inside a believable near-future space-station observation deck with Earth outside, soft instrument light and physically accurate reflections. Preserve clothing and human appearance.",
    "space-station" => "Place the subject inside a believable near-future space-station observation deck with Earth outside, soft instrument light and physically accurate reflections. Preserve clothing and human appearance.",
    "ai_cyberpunk_grounded" => "Transform the environment into a grounded near-future city with layered signage, practical neon and wet materials. Keep technology plausible, color restrained and the subject completely unchanged.",
    "cyberpunk-grounded" => "Transform the environment into a grounded near-future city with layered signage, practical neon and wet materials. Keep technology plausible, color restrained and the subject completely unchanged.",
    "ai_creative_office" => "Place the subject in a realistic contemporary creative office with desks, material samples and soft window light. Keep the environment used and believable rather than showroom-perfect.",
    "creative-office" => "Place the subject in a realistic contemporary creative office with desks, material samples and soft window light. Keep the environment used and believable rather than showroom-perfect.",
    "ai_bookstore" => "Place the subject in a cozy independent bookstore with real shelf depth, warm lamps and natural window fill. Preserve the candid photographic mood and original pose.",
    "bookstore" => "Place the subject in a cozy independent bookstore with real shelf depth, warm lamps and natural window fill. Preserve the candid photographic mood and original pose.",
    "ai_subtle_bald" => "Remove only the subject’s hair and reconstruct a natural scalp with correct skin texture, head shape, hairline transition and scene lighting. Change nothing else in the image.",
    "subtle-bald" => "Remove only the subject’s hair and reconstruct a natural scalp with correct skin texture, head shape, hairline transition and scene lighting. Change nothing else in the image.",
    "ai_hair_color_brown" => "Change only the visible hair color to natural medium brown, preserving every strand pattern, hairstyle, hair length, texture, highlights, shadows and edge detail. Change nothing else.",
    "hair-color-brown" => "Change only the visible hair color to natural medium brown, preserving every strand pattern, hairstyle, hair length, texture, highlights, shadows and edge detail. Change nothing else.",
    "ai_hair_color_silver" => "Change only the hair pigment to realistic cool silver with natural darker roots and physically consistent highlights. Preserve hairstyle, individual strands, face and all environmental details.",
    "hair-color-silver" => "Change only the hair pigment to realistic cool silver with natural darker roots and physically consistent highlights. Preserve hairstyle, individual strands, face and all environmental details.",
    "ai_glasses" => "Add only a lightweight thin metal eyeglass frame fitted anatomically to the existing face, with correct lens reflections, temple placement and subtle shadows. Do not alter eyes or facial geometry.",
    "glasses" => "Add only a lightweight thin metal eyeglass frame fitted anatomically to the existing face, with correct lens reflections, temple placement and subtle shadows. Do not alter eyes or facial geometry.",
    "ai_tiktok_face_clean_retouch" => "Apply restrained professional facial retouching: slightly even temporary redness and shine while retaining pores, fine lines, moles, natural asymmetry and real skin color. Do not reshape or beautify the face. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-clean-retouch" => "Apply restrained professional facial retouching: slightly even temporary redness and shine while retaining pores, fine lines, moles, natural asymmetry and real skin color. Do not reshape or beautify the face. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_soft_glow" => "Add a realistic hydrated skin glow concentrated on natural high points, never plastic smoothing. Preserve pores and avoid clipped highlights. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-soft-glow" => "Add a realistic hydrated skin glow concentrated on natural high points, never plastic smoothing. Preserve pores and avoid clipped highlights. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_peach_blush" => "Apply translucent peach blush symmetrically across the natural cheek area, blended into skin texture and source light. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-peach-blush" => "Apply translucent peach blush symmetrically across the natural cheek area, blended into skin texture and source light. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_douyin_glam" => "Add refined luminous makeup with thin eyeliner, separated lashes, soft pink blush, glossy gradient lips and tiny controlled highlights. Keep it photographic, not doll-like. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-douyin-glam" => "Add refined luminous makeup with thin eyeliner, separated lashes, soft pink blush, glossy gradient lips and tiny controlled highlights. Keep it photographic, not doll-like. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_cold_girl" => "Add believable cold-weather rosy cheeks and nose, cool shimmer near the eyes and moisturized pink lips, matching the current environment. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-cold-girl" => "Add believable cold-weather rosy cheeks and nose, cool shimmer near the eyes and moisturized pink lips, matching the current environment. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_latte_makeup" => "Apply coordinated warm caramel-brown eyeshadow, restrained bronzer and nude-brown lips using realistic cosmetic texture and cohesive undertones. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-latte-makeup" => "Apply coordinated warm caramel-brown eyeshadow, restrained bronzer and nude-brown lips using realistic cosmetic texture and cohesive undertones. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_siren_eyes" => "Add elongated soft smoky eyeliner following each lash line and outer corner. Preserve exact eye geometry and gaze; do not stretch the eyes. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-siren-eyes" => "Add elongated soft smoky eyeliner following each lash line and outer corner. Preserve exact eye geometry and gaze; do not stretch the eyes. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_brown_contacts" => "Change only both irises to believable honey brown with preserved pupil size, limbal ring, iris fibers, catchlights and corneal reflections. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-brown-contacts" => "Change only both irises to believable honey brown with preserved pupil size, limbal ring, iris fibers, catchlights and corneal reflections. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_gray_contacts" => "Change only both irises to natural smoky gray, maintaining identical pattern density, pupil, reflections and symmetrical color strength. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-gray-contacts" => "Change only both irises to natural smoky gray, maintaining identical pattern density, pupil, reflections and symmetrical color strength. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_blue_contacts" => "Change only both irises to realistic cool blue with detailed radial fibers and original lighting; never color the sclera or eyelids. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-blue-contacts" => "Change only both irises to realistic cool blue with detailed radial fibers and original lighting; never color the sclera or eyelids. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_thin_glasses" => "Add thin metal optical glasses fitted to the nose bridge and ears, with correct lens refraction, reflections, temple occlusion and contact shadows. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-thin-glasses" => "Add thin metal optical glasses fitted to the nose bridge and ears, with correct lens refraction, reflections, temple occlusion and contact shadows. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_pearl_earrings" => "Add matching small pearl earrings attached to visible earlobes with realistic scale, soft reflections and correct hair occlusion. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-pearl-earrings" => "Add matching small pearl earrings attached to visible earlobes with realistic scale, soft reflections and correct hair occlusion. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_nose_stud" => "Add one tiny metallic nose stud at an anatomically plausible position with a small highlight and contact shadow. Change nothing else. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-nose-stud" => "Add one tiny metallic nose stud at an anatomically plausible position with a small highlight and contact shadow. Change nothing else. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_butterflies" => "Add three small realistic butterflies near the temples and outer cheeks, spaced naturally without covering the eyes, nose or mouth. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-butterflies" => "Add three small realistic butterflies near the temples and outer cheeks, spaced naturally without covering the eyes, nose or mouth. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_rhinestones" => "Add a sparse symmetrical arrangement of small cosmetic rhinestones near brows and cheekbones with correct adhesion, highlights and skin shadows. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-rhinestones" => "Add a sparse symmetrical arrangement of small cosmetic rhinestones near brows and cheekbones with correct adhesion, highlights and skin shadows. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_cyber_lines" => "Add thin futuristic luminous circuit lines along safe facial contours, avoiding eyes and lips, with subtle emission and correct skin occlusion. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-cyber-lines" => "Add thin futuristic luminous circuit lines along safe facial contours, avoiding eyes and lips, with subtle emission and correct skin occlusion. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_puppy" => "Add soft costume puppy ears anchored to the head and a small nose overlay aligned to the real nose. Do not reshape the face or add an animal muzzle. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-puppy" => "Add soft costume puppy ears anchored to the head and a small nose overlay aligned to the real nose. Do not reshape the face or add an animal muzzle. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_bunny" => "Add realistic plush bunny ears on a nearly invisible headband, following head pose, perspective, gravity and hair occlusion. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-bunny" => "Add realistic plush bunny ears on a nearly invisible headband, following head pose, perspective, gravity and hair occlusion. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_pixel_shades" => "Add blocky pixel-art sunglasses as a physical novelty prop aligned to the nose and ears with coherent perspective and shadows. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-pixel-shades" => "Add blocky pixel-art sunglasses as a physical novelty prop aligned to the nose and ears with coherent perspective and shadows. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_orchid_ear" => "Add one small fresh orchid tucked securely into the hair just above the most visible ear. Keep the real hairstyle unchanged; weave the stem beneath several hair strands and preserve correct ear and hair occlusion. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-orchid-ear" => "Add one small fresh orchid tucked securely into the hair just above the most visible ear. Keep the real hairstyle unchanged; weave the stem beneath several hair strands and preserve correct ear and hair occlusion. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_butterfly_hairpin" => "Add a delicate butterfly hairpin secured into the hair, with fine metal wings, tiny highlights and stable placement that follows the head angle. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-butterfly-hairpin" => "Add a delicate butterfly hairpin secured into the hair, with fine metal wings, tiny highlights and stable placement that follows the head angle. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_daisy_clips" => "Add two or three tiny daisy hair clips distributed along one temple, aligned to the hair surface with believable clip tension, scale and shadows. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-daisy-clips" => "Add two or three tiny daisy hair clips distributed along one temple, aligned to the hair surface with believable clip tension, scale and shadows. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_pixel_mario_cap" => "Add a deliberately low-resolution red retro-game cap above the hairline, made of sharp square pixels with nearest-neighbor edges. Track the head angle while leaving the real face and hair unchanged. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-pixel-mario-cap" => "Add a deliberately low-resolution red retro-game cap above the hairline, made of sharp square pixels with nearest-neighbor edges. Track the head angle while leaving the real face and hair unchanged. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_pixel_bunny_ears" => "Add a pair of white-and-pink 8-bit bunny ears anchored symmetrically above the head with crisp block pixels, correct head rotation and no modification to human ears. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-pixel-bunny-ears" => "Add a pair of white-and-pink 8-bit bunny ears anchored symmetrically above the head with crisp block pixels, correct head rotation and no modification to human ears. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_pixel_sunglasses" => "Add black 8-bit deal-with-it sunglasses aligned across both eyes and the nose bridge. Keep eye anatomy and facial geometry intact beneath the opaque sticker. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-pixel-sunglasses" => "Add black 8-bit deal-with-it sunglasses aligned across both eyes and the nose bridge. Keep eye anatomy and facial geometry intact beneath the opaque sticker. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_prank_long_face" => "Create an intentionally comedic long-face effect by vertically stretching only the mid-face and lower face while keeping the person recognizable, both eyes aligned, the background completely straight and hair unchanged. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-prank-long-face" => "Create an intentionally comedic long-face effect by vertically stretching only the mid-face and lower face while keeping the person recognizable, both eyes aligned, the background completely straight and hair unchanged. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_prank_big_eyes" => "Enlarge both eyes equally into a cute exaggerated look while retaining the original irises, gaze, eyelids and identity. Do not alter nose, mouth, hair or background. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-prank-big-eyes" => "Enlarge both eyes equally into a cute exaggerated look while retaining the original irises, gaze, eyelids and identity. Do not alter nose, mouth, hair or background. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_prank_beard" => "Add a dense but clearly playful dark mustache and short beard mapped to the upper lip, chin and jaw, following facial curvature and preserving the real mouth. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-prank-beard" => "Add a dense but clearly playful dark mustache and short beard mapped to the upper lip, chin and jaw, following facial curvature and preserving the real mouth. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_prank_cat_cap" => "Add an oversized plush cat hat fitted over the hair and head, with soft fur, ears and correct shadows while leaving the face visible and recognizable. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-prank-cat-cap" => "Add an oversized plush cat hat fitted over the hair and head, with soft fur, ears and correct shadows while leaving the face visible and recognizable. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_meme_sigma_boy" => "For this intentional meme transformation only, override the no-reshape rule for the listed anchors. Create an exaggerated Sigma/Chad expression with one subtly raised eyebrow, narrowed confident eyes, pronounced cheekbones, a very broad angular jaw and projected cleft chin. Keep the same recognizable person, skin texture, hair, ears, neck, camera and perfectly straight background. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-meme-sigma-boy" => "For this intentional meme transformation only, override the no-reshape rule for the listed anchors. Create an exaggerated Sigma/Chad expression with one subtly raised eyebrow, narrowed confident eyes, pronounced cheekbones, a very broad angular jaw and projected cleft chin. Keep the same recognizable person, skin texture, hair, ears, neck, camera and perfectly straight background. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_meme_gigachad" => "For this intentional meme transformation only, reshape the listed facial regions into an absurdly chiseled square jaw, large chin and sharp cheek planes, then apply hard directional black-and-white portrait lighting. Preserve recognizable eyes, nose, hair, pose and the entire background geometry. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-meme-gigachad" => "For this intentional meme transformation only, reshape the listed facial regions into an absurdly chiseled square jaw, large chin and sharp cheek planes, then apply hard directional black-and-white portrait lighting. Preserve recognizable eyes, nose, hair, pose and the entire background geometry. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_meme_mewing" => "For this intentional meme transformation only, create a humorous mewing-after look: expand the lower jaw laterally, define the mandibular angle, project the chin slightly and hollow the cheeks. Treat this strictly as fictional visual comedy, not a real physical result. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-meme-mewing" => "For this intentional meme transformation only, create a humorous mewing-after look: expand the lower jaw laterally, define the mandibular angle, project the chin slightly and hollow the cheeks. Treat this strictly as fictional visual comedy, not a real physical result. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_meme_aura" => "Add a mildly exaggerated sharp jaw and calm narrowed eyes, surrounded by an intentionally excessive luminous aura, backlight rays and subtle floating particles. Keep the effect humorous, the face recognizable and the real environment visible. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-meme-aura" => "Add a mildly exaggerated sharp jaw and calm narrowed eyes, surrounded by an intentionally excessive luminous aura, backlight rays and subtle floating particles. Keep the effect humorous, the face recognizable and the real environment visible. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "ai_tiktok_face_meme_uncanny_smile" => "For this intentional meme transformation only, widen the smile slightly beyond normal and hold both eyes unusually open for a clean uncanny effect. Keep teeth count plausible, preserve identity and avoid gore or horror damage. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "tiktok-face-meme-uncanny-smile" => "For this intentional meme transformation only, widen the smile slightly beyond normal and hold both eyes unusually open for a clean uncanny effect. Keep teeth count plausible, preserve identity and avoid gore or horror damage. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
];

$FILTER_CATALOG_META = json_decode(<<<'JSON'
[
  {
    "id": "ai_natural_window",
    "orig_id": "natural-window",
    "name": "Ánh sáng cửa sổ",
    "category": "Chân thực",
    "prompt": "Add soft directional daylight from the nearest plausible window, with gentle facial modeling, realistic shadow falloff and neutral white balance. Keep the room, weather and time of day consistent with the original image.",
    "colors": [
      "#F59E0B",
      "#78350F"
    ],
    "symbol": "sun.max",
    "emoji": "☀️"
  },
  {
    "id": "ai_golden_hour",
    "orig_id": "golden-hour",
    "name": "Golden hour",
    "category": "Chân thực",
    "prompt": "Shift the scene to believable late-afternoon golden hour. Add warm low-angle sunlight from one consistent direction, long soft shadows, subtle rim light and natural atmospheric warmth without changing the location.",
    "colors": [
      "#F59E0B",
      "#78350F"
    ],
    "symbol": "sun.max",
    "emoji": "☀️"
  },
  {
    "id": "ai_blue_hour",
    "orig_id": "blue-hour",
    "name": "Blue hour",
    "category": "Chân thực",
    "prompt": "Render the same scene during blue hour with cool ambient skylight, restrained warm practical lights and realistic low-light exposure. Preserve local architecture, weather, subject placement and all objects.",
    "colors": [
      "#3B82F6",
      "#1E3A8A"
    ],
    "symbol": "moon.stars",
    "emoji": "🌌"
  },
  {
    "id": "ai_studio_neutral",
    "orig_id": "studio-neutral",
    "name": "Studio trung tính",
    "category": "Chân thực",
    "prompt": "Apply premium neutral studio portrait lighting that could physically exist in the current space: large soft key, mild fill and subtle separation light. Preserve the original background and avoid artificial skin smoothing.",
    "colors": [
      "#F59E0B",
      "#78350F"
    ],
    "symbol": "sun.max",
    "emoji": "☀️"
  },
  {
    "id": "ai_city_neon_rain",
    "orig_id": "city-neon-rain",
    "name": "Phố neon sau mưa",
    "category": "Đô thị",
    "prompt": "Transform the background into a believable nearby city street after rain, with wet asphalt reflections, restrained neon signage and mixed cool-warm night lighting. Match reflections and shadows to the subject.",
    "colors": [
      "#0EA5E9",
      "#1E3A8A"
    ],
    "symbol": "sparkles",
    "emoji": "🌆"
  },
  {
    "id": "ai_night_market",
    "orig_id": "night-market",
    "name": "Chợ đêm",
    "category": "Đô thị",
    "prompt": "Place the subject naturally in a lively Southeast Asian night market with food stalls, practical bulbs, light smoke and realistic crowd depth. Preserve pose and clothing; use warm key light plus cool ambient fill.",
    "colors": [
      "#0EA5E9",
      "#1E3A8A"
    ],
    "symbol": "sparkles",
    "emoji": "🏮"
  },
  {
    "id": "ai_rooftop_night",
    "orig_id": "rooftop-night",
    "name": "Sân thượng đêm",
    "category": "Đô thị",
    "prompt": "Move the scene to a realistic city rooftop at night with distant skyline bokeh, light wind and cool ambient sky. Use a plausible warm nearby practical light to illuminate the subject.",
    "colors": [
      "#0EA5E9",
      "#1E3A8A"
    ],
    "symbol": "sparkles",
    "emoji": "🏙️"
  },
  {
    "id": "ai_convenience_store",
    "orig_id": "convenience-store",
    "name": "Cửa hàng tiện lợi",
    "category": "Đô thị",
    "prompt": "Place the subject outside a real convenience store at night, with fluorescent interior light, glass reflections and ordinary street detail. Keep branding indistinct and make lighting physically consistent.",
    "colors": [
      "#0EA5E9",
      "#1E3A8A"
    ],
    "symbol": "sparkles",
    "emoji": "🌆"
  },
  {
    "id": "ai_spring_garden",
    "orig_id": "spring-garden",
    "name": "Vườn xuân",
    "category": "Mùa & thời tiết",
    "prompt": "Place the subject in a believable spring garden with fresh foliage, small seasonal blossoms and soft morning light. Keep plant scale natural and use realistic background depth without covering the subject.",
    "colors": [
      "#EC4899",
      "#831843"
    ],
    "symbol": "leaf",
    "emoji": "🌸"
  },
  {
    "id": "ai_summer_coast",
    "orig_id": "summer-coast",
    "name": "Bờ biển mùa hè",
    "category": "Mùa & thời tiết",
    "prompt": "Move the scene to a real summer coastline with bright but controlled daylight, pale sky haze, natural sea reflections and a gentle breeze. Match sun direction, skin highlights and ground shadows.",
    "colors": [
      "#06B6D4",
      "#0E7490"
    ],
    "symbol": "sun.max",
    "emoji": "🏖️"
  },
  {
    "id": "ai_winter_snow",
    "orig_id": "winter-snow",
    "name": "Tuyết mùa đông",
    "category": "Mùa & thời tiết",
    "prompt": "Create a realistic winter environment with light snowfall, cold diffuse daylight, visible snow accumulation and subtle breath only if appropriate. Keep skin tone natural and shadows consistent.",
    "colors": [
      "#60A5FA",
      "#1E3A8A"
    ],
    "symbol": "snowflake",
    "emoji": "❄️"
  },
  {
    "id": "ai_morning_fog",
    "orig_id": "morning-fog",
    "name": "Sương sớm",
    "category": "Mùa & thời tiết",
    "prompt": "Add natural early-morning fog that increases with distance, preserving sharp foreground facial detail and realistic atmospheric perspective. Use cool ambient light with a faint warm horizon.",
    "colors": [
      "#EC4899",
      "#831843"
    ],
    "symbol": "leaf",
    "emoji": "🌫️"
  },
  {
    "id": "ai_highlands",
    "orig_id": "highlands",
    "name": "Cao nguyên mờ sương",
    "category": "Du lịch & thiên nhiên",
    "prompt": "Place the subject at a real misty highland viewpoint with layered mountains, low clouds and cool diffuse daylight. Preserve realistic scale and prevent the background from looking like a painted backdrop.",
    "colors": [
      "#10B981",
      "#064E3B"
    ],
    "symbol": "mountain.2",
    "emoji": "🌲"
  },
  {
    "id": "ai_pine_forest",
    "orig_id": "pine-forest",
    "name": "Rừng thông",
    "category": "Du lịch & thiên nhiên",
    "prompt": "Place the subject in a natural pine forest with vertical trunks, soft ground cover and directional sunlight filtered through the canopy. Match dappled light accurately across the subject.",
    "colors": [
      "#10B981",
      "#064E3B"
    ],
    "symbol": "mountain.2",
    "emoji": "🌲"
  },
  {
    "id": "ai_desert_dusk",
    "orig_id": "desert-dusk",
    "name": "Sa mạc hoàng hôn",
    "category": "Du lịch & thiên nhiên",
    "prompt": "Place the subject in a plausible desert at dusk with textured sand, distant dunes, warm horizon light and cool open-sky fill. Maintain correct footprints, shadows and atmospheric scale.",
    "colors": [
      "#F59E0B",
      "#78350F"
    ],
    "symbol": "sun.haze",
    "emoji": "🏜️"
  },
  {
    "id": "ai_rice_field",
    "orig_id": "rice-field",
    "name": "Cánh đồng lúa",
    "category": "Du lịch & thiên nhiên",
    "prompt": "Place the subject beside a real rice field with layered green rows, subtle water reflections and warm late-afternoon light. Keep regional details respectful and physically accurate.",
    "colors": [
      "#10B981",
      "#064E3B"
    ],
    "symbol": "mountain.2",
    "emoji": "🌾"
  },
  {
    "id": "ai_polaroid_90s",
    "orig_id": "polaroid-90s",
    "name": "Polaroid thập niên 90",
    "category": "Retro & editorial",
    "prompt": "Apply an authentic 1990s instant-film look with slightly warm color, gentle flash, soft optical detail and believable chemical variation. Do not add a paper border or change scene content.",
    "colors": [
      "#F97316",
      "#7C2D12"
    ],
    "symbol": "camera.filters",
    "emoji": "🎞️"
  },
  {
    "id": "ai_y2k_digital",
    "orig_id": "y2k-digital",
    "name": "Máy ảnh số Y2K",
    "category": "Retro & editorial",
    "prompt": "Render the photo like an early-2000s compact digital camera: small-sensor flash, mild highlight clipping, realistic chroma noise and cool auto white balance, without distorting the face.",
    "colors": [
      "#F97316",
      "#7C2D12"
    ],
    "symbol": "camera",
    "emoji": "📷"
  },
  {
    "id": "ai_vhs_still",
    "orig_id": "vhs-still",
    "name": "Khung hình VHS",
    "category": "Retro & editorial",
    "prompt": "Create a restrained VHS-era video still with authentic analog softness, slight color bleed and subtle scan noise. Keep the image readable and avoid heavy glitches across the face.",
    "colors": [
      "#F97316",
      "#7C2D12"
    ],
    "symbol": "video",
    "emoji": "📼"
  },
  {
    "id": "ai_fashion_magazine",
    "orig_id": "fashion-magazine",
    "name": "Tạp chí thời trang",
    "category": "Retro & editorial",
    "prompt": "Apply a premium fashion-editorial finish using the existing location: precise color, sculpted but plausible light and controlled background separation. Preserve clothing design and exact body proportions.",
    "colors": [
      "#F97316",
      "#7C2D12"
    ],
    "symbol": "camera.aperture",
    "emoji": "📸"
  },
  {
    "id": "ai_zinegeist",
    "orig_id": "zinegeist",
    "name": "Zinegeist",
    "category": "Retro & editorial",
    "prompt": "Apply a tactile analog zine mood using subtle photocopy texture, paper grain and restrained hand-cut collage accents only around the outer background. Keep the face and body fully photographic and unobstructed.",
    "colors": [
      "#F97316",
      "#7C2D12"
    ],
    "symbol": "camera.filters",
    "emoji": "🎞️"
  },
  {
    "id": "ai_cool_blue",
    "orig_id": "cool-blue",
    "name": "Cool Blue",
    "category": "Xu hướng 2026",
    "prompt": "Apply a sophisticated icy-blue visual atmosphere with cool daylight, frosted reflective accents and restrained glacier tones. Maintain natural skin color through believable mixed lighting.",
    "colors": [
      "#3B82F6",
      "#1E40AF"
    ],
    "symbol": "wand.and.stars",
    "emoji": "✨"
  },
  {
    "id": "ai_glitchy_glam",
    "orig_id": "glitchy-glam",
    "name": "Glitchy Glam",
    "category": "Xu hướng 2026",
    "prompt": "Create polished beauty-editorial lighting with a few intentional digital chromatic offsets confined to distant highlights and background edges. Keep the face, eyes and body free of glitches.",
    "colors": [
      "#3B82F6",
      "#1E40AF"
    ],
    "symbol": "wand.and.stars",
    "emoji": "✨"
  },
  {
    "id": "ai_vamp_romantic",
    "orig_id": "vamp-romantic",
    "name": "Vamp Romantic",
    "category": "Xu hướng 2026",
    "prompt": "Create an elegant dark-romantic evening atmosphere with deep burgundy, black velvet and candlelit warmth. Preserve the person’s real face and clothing; avoid vampire anatomy, fangs or fantasy skin.",
    "colors": [
      "#BE123C",
      "#4C0519"
    ],
    "symbol": "flame",
    "emoji": "🥀"
  },
  {
    "id": "ai_extra_celestial",
    "orig_id": "extra-celestial",
    "name": "Extra Celestial",
    "category": "Xu hướng 2026",
    "prompt": "Create a photorealistic near-future setting with opalescent surfaces, subtle lunar reflections and soft sci-fi architecture. Keep all effects physically plausible and avoid alien facial changes.",
    "colors": [
      "#6366F1",
      "#312E81"
    ],
    "symbol": "sparkles",
    "emoji": "🪐"
  },
  {
    "id": "ai_poetcore",
    "orig_id": "poetcore",
    "name": "Poetcore",
    "category": "Xu hướng 2026",
    "prompt": "Place the subject in a lived-in literary setting with vintage books, a fountain pen, worn wood and soft north-window light. Keep the environment intimate, realistic and spatially coherent.",
    "colors": [
      "#A16207",
      "#422006"
    ],
    "symbol": "book",
    "emoji": "📖"
  },
  {
    "id": "ai_birthday_home",
    "orig_id": "birthday-home",
    "name": "Sinh nhật tại nhà",
    "category": "Lễ hội & văn hóa",
    "prompt": "Create a believable intimate home birthday setting with a modest cake, warm string lights and a few balloons placed behind the subject. Preserve real room geometry and natural candid lighting.",
    "colors": [
      "#EF4444",
      "#7F1D1D"
    ],
    "symbol": "party.popper",
    "emoji": "🎂"
  },
  {
    "id": "ai_lunar_new_year",
    "orig_id": "lunar-new-year",
    "name": "Tết Việt Nam",
    "category": "Lễ hội & văn hóa",
    "prompt": "Create a respectful contemporary Vietnamese Lunar New Year setting with restrained red-gold décor, apricot or peach blossoms and warm family-home lighting. Preserve the subject’s real identity and outfit.",
    "colors": [
      "#EF4444",
      "#7F1D1D"
    ],
    "symbol": "party.popper",
    "emoji": "🧧"
  },
  {
    "id": "ai_christmas_home",
    "orig_id": "christmas-home",
    "name": "Giáng sinh ấm áp",
    "category": "Lễ hội & văn hóa",
    "prompt": "Create a believable cozy Christmas interior with a naturally lit tree, warm practical lamps and subtle winter ambience outside. Preserve the room perspective and avoid excessive decorations.",
    "colors": [
      "#DC2626",
      "#14532D"
    ],
    "symbol": "sparkles",
    "emoji": "🎄"
  },
  {
    "id": "ai_valentine_evening",
    "orig_id": "valentine-evening",
    "name": "Valentine tối",
    "category": "Lễ hội & văn hóa",
    "prompt": "Create an understated romantic evening environment with warm restaurant or café light, a few deep-red floral accents and realistic background bokeh. Keep the result mature and natural.",
    "colors": [
      "#EF4444",
      "#7F1D1D"
    ],
    "symbol": "heart.fill",
    "emoji": "🌹"
  },
  {
    "id": "ai_enchanted_forest",
    "orig_id": "enchanted-forest",
    "name": "Rừng huyền ảo chân thực",
    "category": "Fantasy chân thực",
    "prompt": "Create a photorealistic forest with subtle bioluminescent plants and moonlit mist, grounded in real botany and physical lighting. Keep fantasy elements behind and around the unchanged subject.",
    "colors": [
      "#8B5CF6",
      "#4C1D95"
    ],
    "symbol": "moon.stars",
    "emoji": "🌙"
  },
  {
    "id": "ai_moonlit_castle",
    "orig_id": "moonlit-castle",
    "name": "Lâu đài dưới trăng",
    "category": "Fantasy chân thực",
    "prompt": "Place the subject at a realistic stone-castle courtyard under moonlight with warm torch fill, accurate masonry and atmospheric depth. Avoid costumes, crowns and facial alteration.",
    "colors": [
      "#8B5CF6",
      "#4C1D95"
    ],
    "symbol": "moon.stars",
    "emoji": "🏰"
  },
  {
    "id": "ai_space_station",
    "orig_id": "space-station",
    "name": "Trạm không gian",
    "category": "Fantasy chân thực",
    "prompt": "Place the subject inside a believable near-future space-station observation deck with Earth outside, soft instrument light and physically accurate reflections. Preserve clothing and human appearance.",
    "colors": [
      "#6366F1",
      "#1E1B4B"
    ],
    "symbol": "sparkles",
    "emoji": "🛰️"
  },
  {
    "id": "ai_cyberpunk_grounded",
    "orig_id": "cyberpunk-grounded",
    "name": "Cyberpunk chân thực",
    "category": "Fantasy chân thực",
    "prompt": "Transform the environment into a grounded near-future city with layered signage, practical neon and wet materials. Keep technology plausible, color restrained and the subject completely unchanged.",
    "colors": [
      "#8B5CF6",
      "#4C1D95"
    ],
    "symbol": "moon.stars",
    "emoji": "🌃"
  },
  {
    "id": "ai_creative_office",
    "orig_id": "creative-office",
    "name": "Văn phòng sáng tạo",
    "category": "Phong cách sống",
    "prompt": "Place the subject in a realistic contemporary creative office with desks, material samples and soft window light. Keep the environment used and believable rather than showroom-perfect.",
    "colors": [
      "#14B8A6",
      "#134E4A"
    ],
    "symbol": "cup.and.saucer",
    "emoji": "☕"
  },
  {
    "id": "ai_bookstore",
    "orig_id": "bookstore",
    "name": "Hiệu sách độc lập",
    "category": "Phong cách sống",
    "prompt": "Place the subject in a cozy independent bookstore with real shelf depth, warm lamps and natural window fill. Preserve the candid photographic mood and original pose.",
    "colors": [
      "#14B8A6",
      "#134E4A"
    ],
    "symbol": "cup.and.saucer",
    "emoji": "📚"
  },
  {
    "id": "ai_subtle_bald",
    "orig_id": "subtle-bald",
    "name": "Đầu trọc tự nhiên",
    "category": "Biến đổi có kiểm soát",
    "prompt": "Remove only the subject’s hair and reconstruct a natural scalp with correct skin texture, head shape, hairline transition and scene lighting. Change nothing else in the image.",
    "colors": [
      "#64748B",
      "#1E293B"
    ],
    "symbol": "person.crop.circle",
    "emoji": "🥚"
  },
  {
    "id": "ai_hair_color_brown",
    "orig_id": "hair-color-brown",
    "name": "Tóc nâu tự nhiên",
    "category": "Biến đổi có kiểm soát",
    "prompt": "Change only the visible hair color to natural medium brown, preserving every strand pattern, hairstyle, hair length, texture, highlights, shadows and edge detail. Change nothing else.",
    "colors": [
      "#78350F",
      "#451A03"
    ],
    "symbol": "person.crop.circle",
    "emoji": "💇"
  },
  {
    "id": "ai_hair_color_silver",
    "orig_id": "hair-color-silver",
    "name": "Tóc bạc thời trang",
    "category": "Biến đổi có kiểm soát",
    "prompt": "Change only the hair pigment to realistic cool silver with natural darker roots and physically consistent highlights. Preserve hairstyle, individual strands, face and all environmental details.",
    "colors": [
      "#64748B",
      "#1E293B"
    ],
    "symbol": "person.crop.circle",
    "emoji": "🤍"
  },
  {
    "id": "ai_glasses",
    "orig_id": "glasses",
    "name": "Kính gọng mảnh (Control)",
    "category": "Biến đổi có kiểm soát",
    "prompt": "Add only a lightweight thin metal eyeglass frame fitted anatomically to the existing face, with correct lens reflections, temple placement and subtle shadows. Do not alter eyes or facial geometry.",
    "colors": [
      "#64748B",
      "#1E293B"
    ],
    "symbol": "eyeglasses",
    "emoji": "👓"
  },
  {
    "id": "ai_tiktok_face_clean_retouch",
    "orig_id": "tiktok-face-clean-retouch",
    "name": "Retouch tự nhiên",
    "category": "TikTok Face · Beauty",
    "prompt": "Apply restrained professional facial retouching: slightly even temporary redness and shine while retaining pores, fine lines, moles, natural asymmetry and real skin color. Do not reshape or beautify the face. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#FB7185",
      "#881337"
    ],
    "symbol": "face.smiling",
    "emoji": "💎"
  },
  {
    "id": "ai_tiktok_face_soft_glow",
    "orig_id": "tiktok-face-soft-glow",
    "name": "Da căng bóng nhẹ",
    "category": "TikTok Face · Beauty",
    "prompt": "Add a realistic hydrated skin glow concentrated on natural high points, never plastic smoothing. Preserve pores and avoid clipped highlights. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#FB7185",
      "#881337"
    ],
    "symbol": "face.smiling",
    "emoji": "✨"
  },
  {
    "id": "ai_tiktok_face_peach_blush",
    "orig_id": "tiktok-face-peach-blush",
    "name": "Má hồng đào",
    "category": "TikTok Face · Makeup",
    "prompt": "Apply translucent peach blush symmetrically across the natural cheek area, blended into skin texture and source light. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#F43F5E",
      "#9F1239"
    ],
    "symbol": "paintbrush",
    "emoji": "🍑"
  },
  {
    "id": "ai_tiktok_face_douyin_glam",
    "orig_id": "tiktok-face-douyin-glam",
    "name": "Glam lấp lánh nhẹ",
    "category": "TikTok Face · Makeup",
    "prompt": "Add refined luminous makeup with thin eyeliner, separated lashes, soft pink blush, glossy gradient lips and tiny controlled highlights. Keep it photographic, not doll-like. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#F43F5E",
      "#9F1239"
    ],
    "symbol": "paintbrush",
    "emoji": "💄"
  },
  {
    "id": "ai_tiktok_face_cold_girl",
    "orig_id": "tiktok-face-cold-girl",
    "name": "Cold girl makeup",
    "category": "TikTok Face · Makeup",
    "prompt": "Add believable cold-weather rosy cheeks and nose, cool shimmer near the eyes and moisturized pink lips, matching the current environment. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#F43F5E",
      "#9F1239"
    ],
    "symbol": "paintbrush",
    "emoji": "🧣"
  },
  {
    "id": "ai_tiktok_face_latte_makeup",
    "orig_id": "tiktok-face-latte-makeup",
    "name": "Latte makeup",
    "category": "TikTok Face · Makeup",
    "prompt": "Apply coordinated warm caramel-brown eyeshadow, restrained bronzer and nude-brown lips using realistic cosmetic texture and cohesive undertones. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#B45309",
      "#451A03"
    ],
    "symbol": "paintbrush",
    "emoji": "☕"
  },
  {
    "id": "ai_tiktok_face_siren_eyes",
    "orig_id": "tiktok-face-siren-eyes",
    "name": "Siren eyes",
    "category": "TikTok Face · Makeup",
    "prompt": "Add elongated soft smoky eyeliner following each lash line and outer corner. Preserve exact eye geometry and gaze; do not stretch the eyes. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#F43F5E",
      "#9F1239"
    ],
    "symbol": "paintbrush",
    "emoji": "🦊"
  },
  {
    "id": "ai_tiktok_face_brown_contacts",
    "orig_id": "tiktok-face-brown-contacts",
    "name": "Lens nâu mật ong",
    "category": "TikTok Face · Eyes",
    "prompt": "Change only both irises to believable honey brown with preserved pupil size, limbal ring, iris fibers, catchlights and corneal reflections. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#06B6D4",
      "#164E63"
    ],
    "symbol": "eye",
    "emoji": "🤎"
  },
  {
    "id": "ai_tiktok_face_gray_contacts",
    "orig_id": "tiktok-face-gray-contacts",
    "name": "Lens xám khói",
    "category": "TikTok Face · Eyes",
    "prompt": "Change only both irises to natural smoky gray, maintaining identical pattern density, pupil, reflections and symmetrical color strength. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#06B6D4",
      "#164E63"
    ],
    "symbol": "eye",
    "emoji": "🩶"
  },
  {
    "id": "ai_tiktok_face_blue_contacts",
    "orig_id": "tiktok-face-blue-contacts",
    "name": "Lens xanh lạnh",
    "category": "TikTok Face · Eyes",
    "prompt": "Change only both irises to realistic cool blue with detailed radial fibers and original lighting; never color the sclera or eyelids. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#06B6D4",
      "#164E63"
    ],
    "symbol": "eye",
    "emoji": "🩵"
  },
  {
    "id": "ai_tiktok_face_thin_glasses",
    "orig_id": "tiktok-face-thin-glasses",
    "name": "Kính gọng mảnh",
    "category": "TikTok Face · Accessories",
    "prompt": "Add thin metal optical glasses fitted to the nose bridge and ears, with correct lens refraction, reflections, temple occlusion and contact shadows. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#6366F1",
      "#312E81"
    ],
    "symbol": "eyeglasses",
    "emoji": "🕶️"
  },
  {
    "id": "ai_tiktok_face_pearl_earrings",
    "orig_id": "tiktok-face-pearl-earrings",
    "name": "Bông tai ngọc trai",
    "category": "TikTok Face · Accessories",
    "prompt": "Add matching small pearl earrings attached to visible earlobes with realistic scale, soft reflections and correct hair occlusion. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#6366F1",
      "#312E81"
    ],
    "symbol": "sparkles",
    "emoji": "🤍"
  },
  {
    "id": "ai_tiktok_face_nose_stud",
    "orig_id": "tiktok-face-nose-stud",
    "name": "Khuyên mũi nhỏ",
    "category": "TikTok Face · Accessories",
    "prompt": "Add one tiny metallic nose stud at an anatomically plausible position with a small highlight and contact shadow. Change nothing else. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#6366F1",
      "#312E81"
    ],
    "symbol": "eyeglasses",
    "emoji": "✨"
  },
  {
    "id": "ai_tiktok_face_butterflies",
    "orig_id": "tiktok-face-butterflies",
    "name": "Bướm quanh mặt",
    "category": "TikTok Face · Decor",
    "prompt": "Add three small realistic butterflies near the temples and outer cheeks, spaced naturally without covering the eyes, nose or mouth. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#D946EF",
      "#701A75"
    ],
    "symbol": "sparkle",
    "emoji": "🦋"
  },
  {
    "id": "ai_tiktok_face_rhinestones",
    "orig_id": "tiktok-face-rhinestones",
    "name": "Đá đính mặt",
    "category": "TikTok Face · Decor",
    "prompt": "Add a sparse symmetrical arrangement of small cosmetic rhinestones near brows and cheekbones with correct adhesion, highlights and skin shadows. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#D946EF",
      "#701A75"
    ],
    "symbol": "sparkles",
    "emoji": "💎"
  },
  {
    "id": "ai_tiktok_face_cyber_lines",
    "orig_id": "tiktok-face-cyber-lines",
    "name": "Cyber face lines",
    "category": "TikTok Face · Decor",
    "prompt": "Add thin futuristic luminous circuit lines along safe facial contours, avoiding eyes and lips, with subtle emission and correct skin occlusion. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#D946EF",
      "#701A75"
    ],
    "symbol": "sparkle",
    "emoji": "⚡"
  },
  {
    "id": "ai_tiktok_face_puppy",
    "orig_id": "tiktok-face-puppy",
    "name": "Mũi tai cún",
    "category": "TikTok Face · Playful",
    "prompt": "Add soft costume puppy ears anchored to the head and a small nose overlay aligned to the real nose. Do not reshape the face or add an animal muzzle. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#FB923C",
      "#7C2D12"
    ],
    "symbol": "pawprint",
    "emoji": "🐶"
  },
  {
    "id": "ai_tiktok_face_bunny",
    "orig_id": "tiktok-face-bunny",
    "name": "Tai thỏ",
    "category": "TikTok Face · Playful",
    "prompt": "Add realistic plush bunny ears on a nearly invisible headband, following head pose, perspective, gravity and hair occlusion. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#FB923C",
      "#7C2D12"
    ],
    "symbol": "pawprint",
    "emoji": "🐰"
  },
  {
    "id": "ai_tiktok_face_pixel_shades",
    "orig_id": "tiktok-face-pixel-shades",
    "name": "Kính pixel",
    "category": "TikTok Face · Playful",
    "prompt": "Add blocky pixel-art sunglasses as a physical novelty prop aligned to the nose and ears with coherent perspective and shadows. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#FB923C",
      "#7C2D12"
    ],
    "symbol": "pawprint",
    "emoji": "🕶️"
  },
  {
    "id": "ai_tiktok_face_orchid_ear",
    "orig_id": "tiktok-face-orchid-ear",
    "name": "Hoa lan cài tai",
    "category": "TikTok Face · Phụ kiện tóc",
    "prompt": "Add one small fresh orchid tucked securely into the hair just above the most visible ear. Keep the real hairstyle unchanged; weave the stem beneath several hair strands and preserve correct ear and hair occlusion. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#F472B6",
      "#831843"
    ],
    "symbol": "crown",
    "emoji": "🌺"
  },
  {
    "id": "ai_tiktok_face_butterfly_hairpin",
    "orig_id": "tiktok-face-butterfly-hairpin",
    "name": "Trâm bướm",
    "category": "TikTok Face · Phụ kiện tóc",
    "prompt": "Add a delicate butterfly hairpin secured into the hair, with fine metal wings, tiny highlights and stable placement that follows the head angle. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#F472B6",
      "#831843"
    ],
    "symbol": "crown",
    "emoji": "🦋"
  },
  {
    "id": "ai_tiktok_face_daisy_clips",
    "orig_id": "tiktok-face-daisy-clips",
    "name": "Kẹp hoa cúc nhỏ",
    "category": "TikTok Face · Phụ kiện tóc",
    "prompt": "Add two or three tiny daisy hair clips distributed along one temple, aligned to the hair surface with believable clip tension, scale and shadows. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#F472B6",
      "#831843"
    ],
    "symbol": "crown",
    "emoji": "🌼"
  },
  {
    "id": "ai_tiktok_face_pixel_mario_cap",
    "orig_id": "tiktok-face-pixel-mario-cap",
    "name": "Mũ game pixel đỏ",
    "category": "TikTok Face · Pixel Sticker",
    "prompt": "Add a deliberately low-resolution red retro-game cap above the hairline, made of sharp square pixels with nearest-neighbor edges. Track the head angle while leaving the real face and hair unchanged. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#22C55E",
      "#14532D"
    ],
    "symbol": "gamecontroller",
    "emoji": "👾"
  },
  {
    "id": "ai_tiktok_face_pixel_bunny_ears",
    "orig_id": "tiktok-face-pixel-bunny-ears",
    "name": "Tai thỏ pixel",
    "category": "TikTok Face · Pixel Sticker",
    "prompt": "Add a pair of white-and-pink 8-bit bunny ears anchored symmetrically above the head with crisp block pixels, correct head rotation and no modification to human ears. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#22C55E",
      "#14532D"
    ],
    "symbol": "gamecontroller",
    "emoji": "🐰"
  },
  {
    "id": "ai_tiktok_face_pixel_sunglasses",
    "orig_id": "tiktok-face-pixel-sunglasses",
    "name": "Kính deal-with-it pixel",
    "category": "TikTok Face · Pixel Sticker",
    "prompt": "Add black 8-bit deal-with-it sunglasses aligned across both eyes and the nose bridge. Keep eye anatomy and facial geometry intact beneath the opaque sticker. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#22C55E",
      "#14532D"
    ],
    "symbol": "gamecontroller",
    "emoji": "🕶️"
  },
  {
    "id": "ai_tiktok_face_prank_long_face",
    "orig_id": "tiktok-face-prank-long-face",
    "name": "Mặt kéo dài hài",
    "category": "TikTok Face · Prank Warp",
    "prompt": "Create an intentionally comedic long-face effect by vertically stretching only the mid-face and lower face while keeping the person recognizable, both eyes aligned, the background completely straight and hair unchanged. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#EAB308",
      "#713F12"
    ],
    "symbol": "theatermasks",
    "emoji": "😜"
  },
  {
    "id": "ai_tiktok_face_prank_big_eyes",
    "orig_id": "tiktok-face-prank-big-eyes",
    "name": "Mắt to cute",
    "category": "TikTok Face · Prank Warp",
    "prompt": "Enlarge both eyes equally into a cute exaggerated look while retaining the original irises, gaze, eyelids and identity. Do not alter nose, mouth, hair or background. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#EAB308",
      "#713F12"
    ],
    "symbol": "theatermasks",
    "emoji": "🥺"
  },
  {
    "id": "ai_tiktok_face_prank_beard",
    "orig_id": "tiktok-face-prank-beard",
    "name": "Râu quai nón hài",
    "category": "TikTok Face · Prank Mask",
    "prompt": "Add a dense but clearly playful dark mustache and short beard mapped to the upper lip, chin and jaw, following facial curvature and preserving the real mouth. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#475569",
      "#0F172A"
    ],
    "symbol": "mustache",
    "emoji": "🧔"
  },
  {
    "id": "ai_tiktok_face_prank_cat_cap",
    "orig_id": "tiktok-face-prank-cat-cap",
    "name": "Mũ mèo bông",
    "category": "TikTok Face · Prank Mask",
    "prompt": "Add an oversized plush cat hat fitted over the hair and head, with soft fur, ears and correct shadows while leaving the face visible and recognizable. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#475569",
      "#0F172A"
    ],
    "symbol": "mustache",
    "emoji": "🐱"
  },
  {
    "id": "ai_tiktok_face_meme_sigma_boy",
    "orig_id": "tiktok-face-meme-sigma-boy",
    "name": "Sigma Boi",
    "category": "TikTok Face · Meme Face Warp",
    "prompt": "For this intentional meme transformation only, override the no-reshape rule for the listed anchors. Create an exaggerated Sigma/Chad expression with one subtly raised eyebrow, narrowed confident eyes, pronounced cheekbones, a very broad angular jaw and projected cleft chin. Keep the same recognizable person, skin texture, hair, ears, neck, camera and perfectly straight background. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#A855F7",
      "#581C87"
    ],
    "symbol": "flame",
    "emoji": "🗿"
  },
  {
    "id": "ai_tiktok_face_meme_gigachad",
    "orig_id": "tiktok-face-meme-gigachad",
    "name": "Gigachad đen trắng",
    "category": "TikTok Face · Meme Face Warp",
    "prompt": "For this intentional meme transformation only, reshape the listed facial regions into an absurdly chiseled square jaw, large chin and sharp cheek planes, then apply hard directional black-and-white portrait lighting. Preserve recognizable eyes, nose, hair, pose and the entire background geometry. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#A855F7",
      "#581C87"
    ],
    "symbol": "flame",
    "emoji": "🗿"
  },
  {
    "id": "ai_tiktok_face_meme_mewing",
    "orig_id": "tiktok-face-meme-mewing",
    "name": "Mewing transition",
    "category": "TikTok Face · Meme Face Warp",
    "prompt": "For this intentional meme transformation only, create a humorous mewing-after look: expand the lower jaw laterally, define the mandibular angle, project the chin slightly and hollow the cheeks. Treat this strictly as fictional visual comedy, not a real physical result. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#A855F7",
      "#581C87"
    ],
    "symbol": "flame",
    "emoji": "🤫"
  },
  {
    "id": "ai_tiktok_face_meme_aura",
    "orig_id": "tiktok-face-meme-aura",
    "name": "Aura +9999",
    "category": "TikTok Face · Meme Face Warp",
    "prompt": "Add a mildly exaggerated sharp jaw and calm narrowed eyes, surrounded by an intentionally excessive luminous aura, backlight rays and subtle floating particles. Keep the effect humorous, the face recognizable and the real environment visible. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#A855F7",
      "#581C87"
    ],
    "symbol": "flame",
    "emoji": "⚡"
  },
  {
    "id": "ai_tiktok_face_meme_uncanny_smile",
    "orig_id": "tiktok-face-meme-uncanny-smile",
    "name": "Uncanny Smile",
    "category": "TikTok Face · Meme Face Warp",
    "prompt": "For this intentional meme transformation only, widen the smile slightly beyond normal and hold both eyes unusually open for a clean uncanny effect. Keep teeth count plausible, preserve identity and avoid gore or horror damage. Preserve the exact facial identity, expression, face proportions, skin texture and head pose. Track the intended facial region precisely, respect hair and hand occlusion, and match the source lighting, perspective, depth, reflections and motion-free photographic detail.",
    "colors": [
      "#A855F7",
      "#581C87"
    ],
    "symbol": "flame",
    "emoji": "👁️"
  }
]
JSON, true);

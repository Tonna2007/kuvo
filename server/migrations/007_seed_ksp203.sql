-- Curated KSP 203 seed sets, taken from the Soma Study web prototype
-- (questions written by hand from Dr Anokwah's lecturer slides).
-- Two prototype questions were corrected here against the 1 Dec 2026
-- lab-manual updates: the Specimen A trichomes question (long, thin
-- trichomes on Tradescantia pallida — the 'simple, uniseriate hairs /
-- hexagonal cells' entry was withdrawn) and the Exercise 3C raphides
-- question (needle-like bundles are Specimen 1, not 2: 1 Raphides,
-- 2 Druses, 3 Prism, 4 Crystal sand). No specimen/powder identity
-- is asserted here that the slides / coursemate work do not name.
-- Fixed UUIDs + ON CONFLICT DO NOTHING make this seed idempotent.

INSERT INTO quiz_sets (id, campus_id, course_code, title, source_type, status, question_count)
VALUES ('7677b3b2-385d-5f01-a166-b1159eaa8108', 'kaaf', 'KSP 203', 'KSP 203 — Anatomy & Microscopy', 'slides', 'live', 8)
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('52563fcb-ea32-59a3-998f-b3cf39421d2e', '7677b3b2-385d-5f01-a166-b1159eaa8108', 1, 'With a 10× eyepiece and the 4× low-power objective in place, what is the total magnification?', '["14×", "40×", "400×", "1,000×"]'::jsonb, 1, 'Total magnification = eyepiece × objective: 10 × 4 = 40×. The same setup gives 400× on the 40× high-power objective.', 'KSP 203 Lecture 3 (Anatomy and Microscopy) / Practical 2')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('74b16edd-1e52-5d4b-a40d-d94c4a49ec9a', '7677b3b2-385d-5f01-a166-b1159eaa8108', 2, 'Why do microscopists usually start examining a slide on low power?', '["It gives the highest magnification", "It moves the image faster", "It provides a wider field of view and greater depth of focus", "It uses less light"]'::jsonb, 2, 'Low power gives a wider field of view and greater depth of focus, so you find your specimen first, then switch up.', 'KSP 203 Lecture 3 (Anatomy and Microscopy) / Practical 2')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('3957098b-9478-5331-9daa-033bc5261ac8', '7677b3b2-385d-5f01-a166-b1159eaa8108', 3, 'You nudge the slide to the right while viewing it. Which way does the image appear to move?', '["To the right", "To the left", "Upwards", "It stays still"]'::jsonb, 1, 'The microscope image is inverted — it moves to the left when the slide moves right.', 'KSP 203 Lecture 3 (Anatomy and Microscopy) / Practical 2')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('cfc9d42c-3b57-5615-89e2-2fdb155b01aa', '7677b3b2-385d-5f01-a166-b1159eaa8108', 4, 'In Practical 2, Exercise 2B, Specimen A had stomata surrounded by four subsidiary cells. What is that stomatal type called?', '["Anomocytic", "Paracytic", "Tetracytic", "Diacytic"]'::jsonb, 2, 'Tetracytic stomata have four subsidiary cells around the guard cells — one of the five stomatal types in Lecture 3.', 'KSP 203 Lecture 3 (Anatomy and Microscopy) / Practical 2')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('65dff898-8505-5481-9ad0-7d83d59dc655', '7677b3b2-385d-5f01-a166-b1159eaa8108', 5, 'For that same Specimen A, which description of the trichomes is correct?', '["Trichomes absent", "Long, thin trichomes", "Branched, stellate hairs", "Glandular hairs only"]'::jsonb, 1, 'Specimen A (Tradescantia pallida) bears long, thin trichomes; its epidermal cells are closely packed with slightly wavy anticlinal walls, and the features are not clear enough for definitive identification.', 'KSP 203 Lecture 3 (Anatomy and Microscopy) / Practical 2')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('db3731ad-d642-5bb6-aadb-8956881a9ec8', '7677b3b2-385d-5f01-a166-b1159eaa8108', 6, 'Which tissue is made of dead cells with thick, lignified walls, built for strength and support?', '["Parenchyma", "Collenchyma", "Sclerenchyma", "Phloem"]'::jsonb, 2, 'Sclerenchyma cells are dead at maturity with heavily lignified walls — the plant''s structural tissue.', 'KSP 203 Lecture 3 (Anatomy and Microscopy) / Practical 2')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('fc4dcf7a-0505-5632-9294-00e5542acb2f', '7677b3b2-385d-5f01-a166-b1159eaa8108', 7, 'In a stem transverse section, which label belongs to the tissue that conducts water and minerals up from the roots?', '["Phloem", "Vascular cambium", "Pith", "Xylem"]'::jsonb, 3, 'Xylem conducts water and dissolved minerals upward; phloem translocates food, and the cambium sits between them.', 'KSP 203 Lecture 3 (Anatomy and Microscopy) / Practical 2')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('a131d101-5608-5b06-8e09-f8a1f2d1b46a', '7677b3b2-385d-5f01-a166-b1159eaa8108', 8, 'Which ground tissue has living cells with unevenly thickened corners, giving flexible support to growing parts?', '["Collenchyma", "Sclerenchyma", "Xylem vessels", "Epidermis"]'::jsonb, 0, 'Collenchyma is living, with walls thickened at the corners — support that can still bend and grow.', 'KSP 203 Lecture 3 (Anatomy and Microscopy) / Practical 2')
ON CONFLICT (id) DO NOTHING;

INSERT INTO quiz_sets (id, campus_id, course_code, title, source_type, status, question_count)
VALUES ('48200f99-05fe-5112-9d21-4044379f0559', 'kaaf', 'KSP 203', 'KSP 203 — Plant MacroMorphology', 'slides', 'live', 8)
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('65aa4987-4d08-5d67-ae63-28e7173d9c3a', '48200f99-05fe-5112-9d21-4044379f0559', 1, 'A cassava leaf in Practical 1 was recorded as alternate and simple, with palmate reticulate venation. Which other feature matched it?', '["Obtuse apex, pinnate venation", "Deeply palmate lobes, acute apex, cordate base, entire margin", "Serrate margin, cuneate base", "Compound, pinnately divided blade"]'::jsonb, 1, 'Cassava: alternate, simple, deeply palmate-lobed, acute apex, cordate base, entire margin, palmate reticulate venation.', 'KSP 203 Lecture 2 (Plant MacroMorphology) / Practical 1')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('bbea7b18-58fb-582d-acd7-c7fe1551ed6d', '48200f99-05fe-5112-9d21-4044379f0559', 2, 'Neem is the odd one out in Station 1 because its leaf is…', '["Opposite and simple", "Alternate and pinnately compound, with serrate margins", "Whorled and entire", "Simple with palmate venation"]'::jsonb, 1, 'Neem: alternate, pinnately compound — lanceolate leaflets, acuminate apex, oblique base, serrate margin.', 'KSP 203 Lecture 2 (Plant MacroMorphology) / Practical 1')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('6bb0074c-f6e4-50d0-800f-790c62cdb75c', '48200f99-05fe-5112-9d21-4044379f0559', 3, 'Calotropis, the leaf chosen for the Station 1 drawing, is best described as…', '["Alternate, palmate lobed, serrate", "Opposite, simple, broadly ovate, obtuse apex, entire margin", "Compound, with lanceolate leaflets", "Alternate, simple, with a cuneate base"]'::jsonb, 1, 'Calotropis: opposite, simple, broadly ovate, obtuse apex, cordate base, entire margin, pinnate venation.', 'KSP 203 Lecture 2 (Plant MacroMorphology) / Practical 1')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('4405698e-fcab-5b56-8cb7-3c525af2c12f', '48200f99-05fe-5112-9d21-4044379f0559', 4, 'Which leaf has a palmate-lobed blade, serrate margin and cuneate base, arranged alternately?', '["Cassava", "Neem", "Castor", "Calotropis"]'::jsonb, 2, 'Castor: alternate, simple, palmate lobed, acute apex, cuneate base, serrate margin, palmate reticulate venation.', 'KSP 203 Lecture 2 (Plant MacroMorphology) / Practical 1')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('4f84ef85-7b36-5616-9742-3557fb29c35c', '48200f99-05fe-5112-9d21-4044379f0559', 5, 'An underground specimen shows nodes, internodes, scale leaves and buds. What is it?', '["A true root", "A rhizome — a modified underground stem", "A tuberous root", "A bulb"]'::jsonb, 1, 'Nodes, internodes, scale leaves and buds are stem features. Their presence means a rhizome, not a true root — roots have none of them.', 'KSP 203 Lecture 2 (Plant MacroMorphology) / Practical 1')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('3d33bf2c-5be9-5830-80fa-bd717951f22e', '48200f99-05fe-5112-9d21-4044379f0559', 6, 'Jackfruit is classified as which kind of fruit?', '["Simple, fleshy, indehiscent", "Multiple, fleshy, indehiscent", "Simple, dry, dehiscent", "Aggregate, dry, indehiscent"]'::jsonb, 1, 'Jackfruit forms from a whole inflorescence, so it is a multiple fruit — fleshy and indehiscent, like tomato and pawpaw are simple and fleshy.', 'KSP 203 Lecture 2 (Plant MacroMorphology) / Practical 1')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('536b0c29-ca6f-5a5f-9ee9-a54675765247', '48200f99-05fe-5112-9d21-4044379f0559', 7, 'The castor seed in Station 6 — oval, brownish-grey, with a caruncle at one end — is from which plant?', '["Carica papaya", "Phaseolus vulgaris", "Ricinus communis", "Allium cepa"]'::jsonb, 2, 'Castor is Ricinus communis; the caruncle is its giveaway appendage. Beans in the same station were Phaseolus vulgaris.', 'KSP 203 Lecture 2 (Plant MacroMorphology) / Practical 1')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('588cb4ac-a3d6-538e-951c-b72bf611dfd7', '48200f99-05fe-5112-9d21-4044379f0559', 8, 'Station 2 paired two well-known barks. Which pair was identified there?', '["Cinnamon and mahogany", "Neem and castor", "Cassava and calotropis", "Pawpaw and tomato"]'::jsonb, 0, 'Bark A was cinnamon and Bark B mahogany — the two barks also used in the pharmacognosy assignment list.', 'KSP 203 Lecture 2 (Plant MacroMorphology) / Practical 1')
ON CONFLICT (id) DO NOTHING;

INSERT INTO quiz_sets (id, campus_id, course_code, title, source_type, status, question_count)
VALUES ('f33fc5b8-2fc4-572d-b66d-7903c2e89a6c', 'kaaf', 'KSP 203', 'KSP 203 — Powders, Starch & Crystals', 'slides', 'live', 8)
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('9b325326-9caa-5b56-b0ad-9d3c61db940f', 'f33fc5b8-2fc4-572d-b66d-7903c2e89a6c', 1, 'Which starch has an eccentric hilum, distinct concentric striations, and very large oval grains?', '["Rice — Oryza sativa", "Maize — Zea mays", "Potato — Solanum tuberosum", "Wheat — Triticum aestivum"]'::jsonb, 2, 'Potato starch: simple, oval, eccentric hilum, distinct concentric rings, and the largest grains of the four.', 'KSP 203 Practical 3 (Powders)')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('00989ecf-bc6a-5126-bbee-9b02ce64ecd7', 'f33fc5b8-2fc4-572d-b66d-7903c2e89a6c', 2, 'Rice starch is the easiest of the four to spot because it is…', '["Very large with an eccentric hilum", "Compound, with very small angular polyhedral grains", "Flat discs with faint striations", "Rounded with a central hilum, medium sized"]'::jsonb, 1, 'Rice starch is compound and very small — tiny angular polyhedral grains, hilum central, striations absent.', 'KSP 203 Practical 3 (Powders)')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('d703afb5-7e87-5c2d-a22b-6638b81ab0eb', 'f33fc5b8-2fc4-572d-b66d-7903c2e89a6c', 3, 'Add iodine solution to rice, maize, potato and wheat starch. What colour does each one turn?', '["Brick red", "Deep blue-black", "Pale yellow", "Green"]'::jsonb, 1, 'All four starches give the classic deep blue-black with iodine — it confirms starch, but the grain shape tells you which one.', 'KSP 203 Practical 3 (Powders)')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('d8f1bebd-8f2b-54f7-af49-800bef984901', 'f33fc5b8-2fc4-572d-b66d-7903c2e89a6c', 4, 'A starch made of flat disc-shaped grains mixed with small spherical ones, faint striations, large relative size — that is…', '["Maize", "Rice", "Potato", "Wheat"]'::jsonb, 3, 'Wheat starch (Triticum aestivum): simple, flat discs plus small spherical grains, hilum central, striations faint, size large.', 'KSP 203 Practical 3 (Powders)')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('9f3ea1d5-5ead-5505-9a0e-57bd7a143a19', 'f33fc5b8-2fc4-572d-b66d-7903c2e89a6c', 5, 'In Exercise 3C, Specimen 1 showed bundles of needle-like crystals. Those are…', '["Prisms", "Raphides", "Druses", "Crystal sand"]'::jsonb, 1, 'Raphides are needle-like calcium oxalate crystals in bundles — in Exercise 3C, Specimen 1 was raphides, 2 a druse (cluster), 3 prismatic, 4 crystal sand.', 'KSP 203 Practical 3 (Powders)')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('41b2ccbb-048b-564c-bfbd-9efaa91966b5', 'f33fc5b8-2fc4-572d-b66d-7903c2e89a6c', 6, 'A druse crystal is best described as…', '["A single large prism", "A spherical cluster of crystals", "A bundle of needles", "Microscopic sandy grains"]'::jsonb, 1, 'A druse is a cluster crystal — many crystals aggregated into a roughly spherical mass.', 'KSP 203 Practical 3 (Powders)')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('a09dca65-e46f-52f1-86b7-25cfcdb448f9', 'f33fc5b8-2fc4-572d-b66d-7903c2e89a6c', 7, 'Why do pharmacognosists record crystal type, shape and distribution so carefully in a powdered drug?', '["Crystals decide the plant''s flower colour", "They are diagnostic — they help identify the drug and spot adulteration", "They measure the drug''s sweetness", "They show how fresh the powder is"]'::jsonb, 1, 'Crystal form is a diagnostic character: each drug has its pattern, so crystals help confirm identity and catch adulterants.', 'KSP 203 Practical 3 (Powders)')
ON CONFLICT (id) DO NOTHING;
INSERT INTO questions (id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide)
VALUES ('d388cbf4-d96a-5851-aa05-7e4b779e7dd1', 'f33fc5b8-2fc4-572d-b66d-7903c2e89a6c', 8, 'Maize (corn) starch grains are…', '["Simple, rounded polyhedral, hilum central, medium sized", "Compound and very small", "Oval with eccentric hilum and rings", "Flat discs only"]'::jsonb, 0, 'Maize starch: simple, rounded polyhedral grains, central hilum, no striations, medium relative size.', 'KSP 203 Practical 3 (Powders)')
ON CONFLICT (id) DO NOTHING;

-- +goose Up
INSERT INTO sub_roles (name, slug, role) VALUES
    ('Bruiser', 'bruiser', 'tank'),
    ('Initiator', 'initiator', 'tank'),
    ('Stalwart', 'stalwart', 'tank'),
    ('Flanker', 'flanker', 'damage'),
    ('Recon', 'recon', 'damage'),
    ('Sharpshooter', 'sharpshooter', 'damage'),
    ('Specialist', 'specialist', 'damage'),
    ('Medic', 'medic', 'support'),
    ('Survivor', 'survivor', 'support'),
    ('Tactician', 'tactician', 'support');

INSERT INTO heroes (name, slug, sub_role_id)
SELECT hero.name, hero.slug, sub_roles.id
FROM (VALUES
    ('Mauga', 'mauga', 'bruiser'),
    ('Orisa', 'orisa', 'bruiser'),
    ('Roadhog', 'roadhog', 'bruiser'),
    ('Zarya', 'zarya', 'bruiser'),
    ('Doomfist', 'doomfist', 'initiator'),
    ('D.Va', 'dva', 'initiator'),
    ('Hazard', 'hazard', 'initiator'),
    ('Winston', 'winston', 'initiator'),
    ('Wrecking Ball', 'wrecking-ball', 'initiator'),
    ('D.Mon', 'dmon', 'stalwart'),
    ('Domina', 'domina', 'stalwart'),
    ('Junker Queen', 'junker-queen', 'stalwart'),
    ('Ramattra', 'ramattra', 'stalwart'),
    ('Reinhardt', 'reinhardt', 'stalwart'),
    ('Sigma', 'sigma', 'stalwart'),
    ('Anran', 'anran', 'flanker'),
    ('Genji', 'genji', 'flanker'),
    ('Reaper', 'reaper', 'flanker'),
    ('Shion', 'shion', 'flanker'),
    ('Tracer', 'tracer', 'flanker'),
    ('Vendetta', 'vendetta', 'flanker'),
    ('Venture', 'venture', 'flanker'),
    ('Echo', 'echo', 'recon'),
    ('Freja', 'freja', 'recon'),
    ('Pharah', 'pharah', 'recon'),
    ('Sierra', 'sierra', 'recon'),
    ('Ashe', 'ashe', 'sharpshooter'),
    ('Cassidy', 'cassidy', 'sharpshooter'),
    ('Hanzo', 'hanzo', 'sharpshooter'),
    ('Sojourn', 'sojourn', 'sharpshooter'),
    ('Widowmaker', 'widowmaker', 'sharpshooter'),
    ('Bastion', 'bastion', 'specialist'),
    ('Emre', 'emre', 'specialist'),
    ('Hudson', 'hudson', 'specialist'),
    ('Junkrat', 'junkrat', 'specialist'),
    ('Mei', 'mei', 'specialist'),
    ('Soldier: 76', 'soldier-76', 'specialist'),
    ('Symmetra', 'symmetra', 'specialist'),
    ('Torbjörn', 'torbjorn', 'specialist'),
    ('Kiriko', 'kiriko', 'medic'),
    ('Lifeweaver', 'lifeweaver', 'medic'),
    ('Mercy', 'mercy', 'medic'),
    ('Moira', 'moira', 'medic'),
    ('Brigitte', 'brigitte', 'survivor'),
    ('Doctrine', 'doctrine', 'survivor'),
    ('Illari', 'illari', 'survivor'),
    ('Juno', 'juno', 'survivor'),
    ('Mizuki', 'mizuki', 'survivor'),
    ('Wuyang', 'wuyang', 'survivor'),
    ('Ana', 'ana', 'tactician'),
    ('Baptiste', 'baptiste', 'tactician'),
    ('Jetpack Cat', 'jetpack-cat', 'tactician'),
    ('Lúcio', 'lucio', 'tactician'),
    ('Sombra', 'sombra', 'tactician'),
    ('Zenyatta', 'zenyatta', 'tactician')
) AS hero (name, slug, sub_role)
LEFT JOIN sub_roles ON sub_roles.slug = hero.sub_role;

INSERT INTO map_types (name, slug) VALUES
    ('Control', 'control'),
    ('Escort', 'escort'),
    ('Flashpoint', 'flashpoint'),
    ('Hybrid', 'hybrid'),
    ('Push', 'push');

INSERT INTO maps (name, slug, map_type_id)
SELECT map.name, map.slug, map_types.id
FROM (VALUES
    ('Antarctic Peninsula', 'antarctic-peninsula', 'control'),
    ('Busan', 'busan', 'control'),
    ('Ilios', 'ilios', 'control'),
    ('Lijiang Tower', 'lijiang-tower', 'control'),
    ('Nepal', 'nepal', 'control'),
    ('Oasis', 'oasis', 'control'),
    ('Samoa', 'samoa', 'control'),
    ('Circuit Royal', 'circuit-royal', 'escort'),
    ('Dorado', 'dorado', 'escort'),
    ('Grímsvötn', 'grimsvotn', 'escort'),
    ('Havana', 'havana', 'escort'),
    ('Junkertown', 'junkertown', 'escort'),
    ('Rialto', 'rialto', 'escort'),
    ('Route 66', 'route-66', 'escort'),
    ('Shambali Monastery', 'shambali-monastery', 'escort'),
    ('Watchpoint: Gibraltar', 'watchpoint-gibraltar', 'escort'),
    ('Aatlis', 'aatlis', 'flashpoint'),
    ('New Junk City', 'new-junk-city', 'flashpoint'),
    ('Suravasa', 'suravasa', 'flashpoint'),
    ('Blizzard World', 'blizzard-world', 'hybrid'),
    ('Eichenwalde', 'eichenwalde', 'hybrid'),
    ('Hollywood', 'hollywood', 'hybrid'),
    ('King''s Row', 'kings-row', 'hybrid'),
    ('Midtown', 'midtown', 'hybrid'),
    ('Neon Junction', 'neon-junction', 'hybrid'),
    ('Numbani', 'numbani', 'hybrid'),
    ('Paraíso', 'paraiso', 'hybrid'),
    ('Colosseo', 'colosseo', 'push'),
    ('Esperança', 'esperanca', 'push'),
    ('New Queen Street', 'new-queen-street', 'push'),
    ('Runasapi', 'runasapi', 'push')
) AS map (name, slug, map_type)
LEFT JOIN map_types ON map_types.slug = map.map_type;

INSERT INTO submaps (name, slug, map_id)
SELECT submap.name, submap.slug, maps.id
FROM (VALUES
    ('Icebreaker', 'antarctic-peninsula-icebreaker', 'antarctic-peninsula'),
    ('Drilling Rig', 'antarctic-peninsula-drilling-rig', 'antarctic-peninsula'),
    ('Anomaly', 'antarctic-peninsula-anomaly', 'antarctic-peninsula'),
    ('Downtown', 'busan-downtown', 'busan'),
    ('Sanctuary', 'busan-sanctuary', 'busan'),
    ('MEKA Base', 'busan-meka-base', 'busan'),
    ('Lighthouse', 'ilios-lighthouse', 'ilios'),
    ('Ruins', 'ilios-ruins', 'ilios'),
    ('Well', 'ilios-well', 'ilios'),
    ('Night Market', 'lijiang-tower-night-market', 'lijiang-tower'),
    ('Garden', 'lijiang-tower-garden', 'lijiang-tower'),
    ('Control Center', 'lijiang-tower-control-center', 'lijiang-tower'),
    ('Village', 'nepal-village', 'nepal'),
    ('Shrine', 'nepal-shrine', 'nepal'),
    ('Sanctum', 'nepal-sanctum', 'nepal'),
    ('City Center', 'oasis-city-center', 'oasis'),
    ('Gardens', 'oasis-gardens', 'oasis'),
    ('University', 'oasis-university', 'oasis'),
    ('Beach', 'samoa-beach', 'samoa'),
    ('Downtown', 'samoa-downtown', 'samoa'),
    ('Volcano', 'samoa-volcano', 'samoa')
) AS submap (name, slug, map)
LEFT JOIN maps ON maps.slug = submap.map;

INSERT INTO ranks (name, slug, position, has_divisions) VALUES
    ('Bronze', 'bronze', 1, true),
    ('Silver', 'silver', 2, true),
    ('Gold', 'gold', 3, true),
    ('Platinum', 'platinum', 4, true),
    ('Emerald', 'emerald', 5, true),
    ('Diamond', 'diamond', 6, true),
    ('Master', 'master', 7, true),
    ('Grandmaster', 'grandmaster', 8, true),
    ('Champion', 'champion', 9, true),
    ('Top 500', 'top-500', 10, false);

INSERT INTO ranked_modes (name, team_size) VALUES
    ('5v5 Role Queue', 5),
    ('6v6 Open Queue', 6),
    ('6v6 Role Queue', 6);

-- +goose Down
TRUNCATE ranked_modes, ranks, submaps, maps, map_types, heroes, sub_roles RESTART IDENTITY;

-- +goose Up
-- +goose StatementBegin

insert into mood (name, range_x, range_y) values
('unpleasant low', array[1,2], array[1,2]),
('unpleasant high', array[1,2], array[4,5]),
('pleasant low', array[4,5], array[1,2]),
('pleasant high', array[4,5], array[4,5]),
('column',array[3],array[1,2,4,5]),
('row',array[1,2,4,5],array[3]),
('medium',array[3],array[3])
ON CONFLICT (name) DO NOTHING;

-- +goose StatementEnd

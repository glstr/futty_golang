package sqlkit

import (
	"database/sql"
	"reflect"
	"strings"
)

func BuildInsertPlaceholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimRight(strings.Repeat("?,", n), ",")
}

func StructTagFieldOrder(input interface{}) ([]string, error) {
	it := reflect.TypeOf(input)
	iv := reflect.ValueOf(input)
	if it.Kind() == reflect.Ptr {
		it = it.Elem()
		iv = reflect.Indirect(iv)
	}
	if it.Kind() != reflect.Struct {
		return nil, ErrNotSupportType
	}
	out := make([]string, 0, it.NumField())
	for i := 0; i < it.NumField(); i++ {
		f := it.Field(i)
		if !f.IsExported() {
			continue
		}
		tag := f.Tag.Get(TagPrefix)
		if tag != "" {
			out = append(out, tag)
		}
	}
	_ = iv
	return out, nil
}

type sqlScanner struct {
	set func(src interface{})
	raw *interface{}
}

func (s *sqlScanner) Scan(src interface{}) error {
	if s.raw != nil {
		*s.raw = src
	}
	if s.set != nil {
		s.set(src)
	}
	return nil
}

func StructTagNullablePointers(input interface{}) (map[string]interface{}, []string) {
	it := reflect.TypeOf(input)
	iv := reflect.ValueOf(input)
	if it.Kind() == reflect.Ptr {
		it = it.Elem()
		iv = reflect.Indirect(iv)
	}
	mp := make(map[string]interface{}, it.NumField())
	order := make([]string, 0, it.NumField())
	for i := 0; i < it.NumField(); i++ {
		f := it.Field(i)
		if !f.IsExported() {
			continue
		}
		tag := f.Tag.Get(TagPrefix)
		if tag == "" {
			continue
		}
		fv := iv.Field(i)
		ft := f.Type
		switch ft.Kind() {
		case reflect.String:
			fi := fv
			mp[tag] = &sqlScanner{set: func(src interface{}) {
				if src == nil {
					return
				}
				switch v := src.(type) {
				case []byte:
					fi.SetString(string(v))
				case string:
					fi.SetString(v)
				}
			}}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			fi := fv
			mp[tag] = &sqlScanner{set: func(src interface{}) {
				if src == nil {
					return
				}
				switch v := src.(type) {
				case int64:
					fi.SetUint(uint64(v))
				case []byte:
					var n uint64
					for _, b := range v {
						if b < '0' || b > '9' {
							return
						}
						n = n*10 + uint64(b-'0')
					}
					fi.SetUint(n)
				case string:
					var n uint64
					for _, b := range []byte(v) {
						if b < '0' || b > '9' {
							return
						}
						n = n*10 + uint64(b-'0')
					}
					fi.SetUint(n)
				}
			}}
		case reflect.Float32, reflect.Float64:
			fi := fv
			mp[tag] = &sqlScanner{set: func(src interface{}) {
				if src == nil {
					return
				}
				switch v := src.(type) {
				case float64:
					fi.SetFloat(v)
				case float32:
					fi.SetFloat(float64(v))
				}
			}}
		default:
			mp[tag] = fv.Addr().Interface()
		}
		order = append(order, tag)
	}
	return mp, order
}

func ToNullIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func NilIfZero(v uint64) interface{} {
	if v == 0 {
		return nil
	}
	return v
}

func NilIfZeroU(v uint) interface{} {
	if v == 0 {
		return nil
	}
	return v
}

func NilIfZeroU32(v uint32) interface{} {
	if v == 0 {
		return nil
	}
	return v
}

func NilIfZeroF(v float64) interface{} {
	if v == 0 {
		return nil
	}
	return v
}

func NullF(v sql.NullFloat64) any {
	if !v.Valid {
		return nil
	}
	return v.Float64
}

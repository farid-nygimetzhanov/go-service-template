package cfgutil

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"github.com/spf13/viper"
)

const defaultEnvFile = ".env"

type loader struct {
	missedENV []string
}

// getDefault возвращает значение тега default, если он задан
func getDefault(field reflect.StructField) (string, bool) {
	val := field.Tag.Get("default")
	if val != "" {
		return val, true
	}
	return "", false
}

func (l *loader) addMissed(field reflect.StructField, tag string) {
	if field.Tag.Get("validate") != "optional" {
		l.missedENV = append(l.missedENV, tag)
	}
}

// LoadConfig загружает конфигурацию в переданную структуру.
// config должен быть указателем на структуру.
// pathPrefix позволяет указать директорию где искать .env файл.
func LoadConfig(config interface{}, pathPrefix ...string) error {
	viper.AutomaticEnv()

	envFilePath := "./" + defaultEnvFile
	if len(pathPrefix) > 0 {
		envFilePath = filepath.Join(append(pathPrefix, defaultEnvFile)...)
	}

	var fileExists bool
	_, err := os.Stat(envFilePath)
	if err == nil {
		fileExists = true
	}

	if fileExists {
		viper.SetConfigFile(envFilePath)
		if err := viper.ReadInConfig(); err != nil {
			return fmt.Errorf("error reading .env file: %w", err)
		}
	}

	l := loader{}
	l.Deep(config)

	if l.missedENV != nil {
		return errors.New("missed ENV configs: " + strings.Join(l.missedENV, ", "))
	}

	return nil
}

func (l *loader) Deep(str interface{}) {
	rv := reflect.ValueOf(str)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		return
	}

	v := rv.Elem()
	t := reflect.TypeOf(str).Elem()

	for i := 0; i < v.NumField(); i++ {
		f := v.Field(i)
		kind := f.Kind()

		switch kind {
		case reflect.Struct:
			l.Deep(f.Addr().Interface())
		case reflect.String:
			tag := t.Field(i).Tag.Get("env")
			if tag != "" { //nolint:nestif
				envByTag := viper.GetString(tag)
				if envByTag == "" {
					if def, ok := getDefault(t.Field(i)); ok {
						envByTag = def
					} else {
						l.addMissed(t.Field(i), tag)
						continue
					}
				}
				f.SetString(envByTag)
			}
		case reflect.Slice:
			if f.Type().Elem().Kind() == reflect.String { //nolint:nestif
				tag := t.Field(i).Tag.Get("env")
				if tag != "" {
					envByTag := viper.GetString(tag)
					if envByTag == "" {
						if def, ok := getDefault(t.Field(i)); ok {
							envByTag = def
						} else {
							l.addMissed(t.Field(i), tag)
							continue
						}
					}
					slice1 := strings.Split(envByTag, ",")
					if len(slice1) > 0 {
						f.Set(reflect.ValueOf(slice1))
					} else {
						slice2 := strings.Split(envByTag, ";")
						f.Set(reflect.ValueOf(slice2))
					}
				}
			}
		case reflect.Map:
			tag := t.Field(i).Tag.Get("env")
			if tag != "" { //nolint:nestif
				envByTag := viper.GetString(tag)
				if envByTag == "" {
					if def, ok := getDefault(t.Field(i)); ok {
						envByTag = def
					} else {
						l.addMissed(t.Field(i), tag)
						continue
					}
				}

				mapPtr := reflect.New(f.Type())
				err := json.Unmarshal([]byte(envByTag), mapPtr.Interface())
				if err != nil {
					panic(fmt.Sprintf("LoadConfig: failed to parse JSON for %s: %v", tag, err))
				}
				f.Set(mapPtr.Elem())
			}
		case reflect.Ptr:
			if !f.IsNil() && f.Elem().Kind() == reflect.Struct {
				l.Deep(f.Interface())
			}
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			tag := t.Field(i).Tag.Get("env")
			if tag == "" {
				continue
			}

			if f.Type() == reflect.TypeOf(time.Duration(0)) { //nolint:nestif
				envByTag := viper.GetDuration(tag)
				if envByTag == time.Duration(0) {
					if def, ok := getDefault(t.Field(i)); ok {
						parsed, err := time.ParseDuration(def)
						if err != nil {
							panic(fmt.Sprintf("LoadConfig: invalid default duration for %s: %v", tag, err))
						}
						f.SetInt(int64(parsed))
						continue
					}
					l.addMissed(t.Field(i), tag)
					continue
				}
				f.SetInt(int64(envByTag))
			} else {
				// Обработка обычных целочисленных типов
				envByTag := viper.GetInt64(tag)
				if envByTag == 0 && !viper.IsSet(tag) {
					if def, ok := getDefault(t.Field(i)); ok {
						viper.SetDefault(tag, def)
						envByTag = viper.GetInt64(tag)
						f.SetInt(envByTag)
						continue
					}
					l.addMissed(t.Field(i), tag)
					continue
				}
				f.SetInt(envByTag)
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			tag := t.Field(i).Tag.Get("env")
			if tag == "" {
				continue
			}

			envByTag := viper.GetUint64(tag)
			if envByTag == 0 && !viper.IsSet(tag) {
				if def, ok := getDefault(t.Field(i)); ok {
					viper.SetDefault(tag, def)
					envByTag = viper.GetUint64(tag)
					f.SetUint(envByTag)
					continue
				}
				l.addMissed(t.Field(i), tag)
				continue
			}
			f.SetUint(envByTag)
		case reflect.Bool:
			tag := t.Field(i).Tag.Get("env")
			if tag == "" {
				continue
			}

			if !viper.IsSet(tag) {
				if def, ok := getDefault(t.Field(i)); ok {
					d := strings.ToLower(strings.TrimSpace(def))
					f.SetBool(d == "true" || d == "1") //nolint:goconst
					continue
				}
				l.addMissed(t.Field(i), tag)
				continue
			}

			envByTag := strings.ToLower(strings.TrimSpace(viper.GetString(tag)))
			if envByTag != "true" && envByTag != "false" && envByTag != "0" && envByTag != "1" {
				l.addMissed(t.Field(i), tag)
				continue
			}

			f.SetBool(envByTag == "true" || envByTag == "1")
		default:
			panic("LoadConfig: unhandled default case '" + kind.String() + "'")
		}
	}
}

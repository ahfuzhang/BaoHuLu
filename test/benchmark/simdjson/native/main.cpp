// Native C++ simdjson benchmark for the BaoHuLu comparison suite.
//
// simdjson is a validating JSON parser, not a JSON serializer and not a Go
// struct decoder. This program therefore reports:
//   * JSONDecode: DOM parse + a full traversal that reads every key and scalar
//     (the closest analogue to decoding all struct fields), and
//   * JSONParse: DOM parse only, as an appendix.
// It also reports an on-demand parse + full traversal as a second appendix.

#include "simdjson.h"

#include <algorithm>
#include <chrono>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <fstream>
#include <iostream>
#include <string>
#include <string_view>
#include <vector>

namespace {

using Clock = std::chrono::steady_clock;

volatile uint64_t g_sink = 0;

struct Options {
  std::string all_types_path;
  std::string value_types_path;
  int samples = 3;
  int duration_ms = 1000;
};

struct Sample {
  double ns_per_op = 0;
  uint64_t iterations = 0;
  uint64_t checksum = 0;
};

[[noreturn]] void fail(const std::string &message) {
  std::cerr << "simdjson native benchmark: " << message << '\n';
  std::exit(1);
}

void print_usage(const char *argv0) {
  std::cerr << "usage: " << argv0
            << " --all-types FILE --value-types FILE [--samples N] "
               "[--duration-ms MS]\n";
}

Options parse_options(int argc, char **argv) {
  Options options;
  for (int i = 1; i < argc; ++i) {
    std::string_view arg = argv[i];
    auto next_value = [&](const char *flag) -> std::string {
      if (i + 1 >= argc) {
        fail(std::string("missing value for ") + flag);
      }
      return argv[++i];
    };
    if (arg == "--all-types") {
      options.all_types_path = next_value("--all-types");
    } else if (arg == "--value-types") {
      options.value_types_path = next_value("--value-types");
    } else if (arg == "--samples") {
      options.samples = std::stoi(next_value("--samples"));
    } else if (arg == "--duration-ms") {
      options.duration_ms = std::stoi(next_value("--duration-ms"));
    } else if (arg == "--help" || arg == "-h") {
      print_usage(argv[0]);
      std::exit(0);
    } else {
      fail("unknown argument: " + std::string(arg));
    }
  }
  if (options.all_types_path.empty() || options.value_types_path.empty()) {
    print_usage(argv[0]);
    std::exit(2);
  }
  if (options.samples < 1 || options.duration_ms < 1) {
    fail("--samples and --duration-ms must be positive");
  }
  return options;
}

simdjson::padded_string load_json(const std::string &path) {
  simdjson::padded_string json;
  auto error = simdjson::padded_string::load(path).get(json);
  if (error) {
    fail("cannot load " + path + ": " + simdjson::error_message(error));
  }
  return json;
}

simdjson::error_code walk_dom(simdjson::dom::element element, uint64_t &sum,
                              uint64_t &count) {
  switch (element.type()) {
    case simdjson::dom::element_type::OBJECT: {
      simdjson::dom::object object;
      if (auto error = element.get_object().get(object); error) {
        return error;
      }
      for (auto field : object) {
        sum += field.key.size();
        ++count;
        if (auto error = walk_dom(field.value, sum, count); error) {
          return error;
        }
      }
      return simdjson::SUCCESS;
    }
    case simdjson::dom::element_type::ARRAY: {
      simdjson::dom::array array;
      if (auto error = element.get_array().get(array); error) {
        return error;
      }
      for (auto child : array) {
        if (auto error = walk_dom(child, sum, count); error) {
          return error;
        }
      }
      return simdjson::SUCCESS;
    }
    case simdjson::dom::element_type::STRING: {
      std::string_view value;
      if (auto error = element.get_string().get(value); error) {
        return error;
      }
      sum += value.size();
      ++count;
      return simdjson::SUCCESS;
    }
    case simdjson::dom::element_type::INT64: {
      int64_t value = 0;
      if (auto error = element.get_int64().get(value); error) {
        return error;
      }
      sum += static_cast<uint64_t>(value);
      ++count;
      return simdjson::SUCCESS;
    }
    case simdjson::dom::element_type::UINT64: {
      uint64_t value = 0;
      if (auto error = element.get_uint64().get(value); error) {
        return error;
      }
      sum += value;
      ++count;
      return simdjson::SUCCESS;
    }
    case simdjson::dom::element_type::DOUBLE: {
      double value = 0;
      if (auto error = element.get_double().get(value); error) {
        return error;
      }
      sum += static_cast<uint64_t>(value);
      ++count;
      return simdjson::SUCCESS;
    }
    case simdjson::dom::element_type::BOOL: {
      bool value = false;
      if (auto error = element.get_bool().get(value); error) {
        return error;
      }
      if (value) {
        ++sum;
      }
      ++count;
      return simdjson::SUCCESS;
    }
    case simdjson::dom::element_type::NULL_VALUE: {
      ++count;
      return simdjson::SUCCESS;
    }
    case simdjson::dom::element_type::BIGINT: {
      std::string_view value;
      if (auto error = element.get_string().get(value); error) {
        return error;
      }
      sum += value.size();
      ++count;
      return simdjson::SUCCESS;
    }
  }
  return simdjson::UNEXPECTED_ERROR;
}

simdjson::error_code walk_ondemand(simdjson::ondemand::value &value,
                                   uint64_t &sum, uint64_t &count) {
  simdjson::ondemand::json_type type;
  if (auto error = value.type().get(type); error) {
    return error;
  }
  switch (type) {
    case simdjson::ondemand::json_type::object: {
      simdjson::ondemand::object object;
      if (auto error = value.get_object().get(object); error) {
        return error;
      }
      for (auto field_result : object) {
        simdjson::ondemand::field field;
        if (auto error = std::move(field_result).get(field); error) {
          return error;
        }
        std::string_view key;
        if (auto error = field.unescaped_key().get(key); error) {
          return error;
        }
        sum += key.size();
        ++count;
        auto &field_value = field.value();
        if (auto error = walk_ondemand(field_value, sum, count); error) {
          return error;
        }
      }
      return simdjson::SUCCESS;
    }
    case simdjson::ondemand::json_type::array: {
      simdjson::ondemand::array array;
      if (auto error = value.get_array().get(array); error) {
        return error;
      }
      for (auto element_result : array) {
        simdjson::ondemand::value element;
        if (auto error = std::move(element_result).get(element); error) {
          return error;
        }
        if (auto error = walk_ondemand(element, sum, count); error) {
          return error;
        }
      }
      return simdjson::SUCCESS;
    }
    case simdjson::ondemand::json_type::string: {
      std::string_view string;
      if (auto error = value.get_string().get(string); error) {
        return error;
      }
      sum += string.size();
      ++count;
      return simdjson::SUCCESS;
    }
    case simdjson::ondemand::json_type::number: {
      double number = 0;
      if (auto error = value.get_double().get(number); error) {
        return error;
      }
      sum += static_cast<uint64_t>(number);
      ++count;
      return simdjson::SUCCESS;
    }
    case simdjson::ondemand::json_type::boolean: {
      bool boolean = false;
      if (auto error = value.get_bool().get(boolean); error) {
        return error;
      }
      if (boolean) {
        ++sum;
      }
      ++count;
      return simdjson::SUCCESS;
    }
    case simdjson::ondemand::json_type::null: {
      bool is_null = false;
      if (auto error = value.is_null().get(is_null); error) {
        return error;
      }
      if (!is_null) {
        return simdjson::INCORRECT_TYPE;
      }
      ++count;
      return simdjson::SUCCESS;
    }
    case simdjson::ondemand::json_type::unknown:
      return simdjson::UNEXPECTED_ERROR;
  }
  return simdjson::UNEXPECTED_ERROR;
}

void verify_input(const simdjson::padded_string &json) {
  simdjson::dom::parser parser;
  simdjson::dom::element document;
  if (auto error = parser.parse(json).get(document); error) {
    fail("input does not parse: " + std::string(simdjson::error_message(error)));
  }
  int64_t int32_value = 0;
  if (auto error = document["Int32Value"].get_int64().get(int32_value); error) {
    fail("input is missing Int32Value: " + std::string(simdjson::error_message(error)));
  }
  if (int32_value != 1) {
    fail("unexpected Int32Value in benchmark input");
  }
}

template <typename Function>
Sample measure(Function &&function, int samples, int duration_ms) {
  uint64_t checksum = 0;

  // Warm up caches, parser allocations, and CPU frequency.
  for (int i = 0; i < 10; ++i) {
    uint64_t value = 0;
    function(value);
    checksum += value;
  }

  auto calibration_start = Clock::now();
  {
    uint64_t value = 0;
    function(value);
    checksum += value;
  }
  auto calibration_elapsed = std::chrono::duration_cast<std::chrono::nanoseconds>(
                                 Clock::now() - calibration_start)
                                 .count();
  if (calibration_elapsed < 1) {
    calibration_elapsed = 1;
  }
  const auto target_ns =
      static_cast<int64_t>(duration_ms) * 1000000LL;
  uint64_t iterations = static_cast<uint64_t>(
      std::max<int64_t>(1, target_ns / calibration_elapsed));

  std::vector<double> samples_ns;
  samples_ns.reserve(static_cast<size_t>(samples));
  for (int sample = 0; sample < samples; ++sample) {
    uint64_t iteration_checksum = 0;
    auto start = Clock::now();
    for (uint64_t i = 0; i < iterations; ++i) {
      uint64_t value = 0;
      function(value);
      iteration_checksum += value;
    }
    auto elapsed_ns =
        std::chrono::duration_cast<std::chrono::nanoseconds>(Clock::now() -
                                                             start)
            .count();
    checksum += iteration_checksum;
    samples_ns.push_back(static_cast<double>(elapsed_ns) /
                         static_cast<double>(iterations));
  }
  g_sink = checksum;
  std::sort(samples_ns.begin(), samples_ns.end());
  double median = samples_ns[samples_ns.size() / 2];
  if (samples_ns.size() % 2 == 0) {
    median = (samples_ns[samples_ns.size() / 2 - 1] + median) / 2.0;
  }
  return Sample{median, iterations, checksum};
}

void emit_result(const char *benchmark, const char *mode, size_t bytes,
                 const Sample &sample) {
  const double bytes_per_second =
      static_cast<double>(bytes) * 1e9 / sample.ns_per_op;
  const double mb_per_second = bytes_per_second / 1e6;
  std::printf(
      "{\"benchmark\":\"%s\",\"mode\":\"%s\",\"bytes\":%zu,"
      "\"iterations\":%llu,\"ns_per_op\":%.3f,"
      "\"mb_per_sec\":%.3f,\"ops_per_sec\":%.3f,"
      "\"checksum\":%llu}\n",
      benchmark, mode, bytes,
      static_cast<unsigned long long>(sample.iterations), sample.ns_per_op,
      mb_per_second, 1e9 / sample.ns_per_op,
      static_cast<unsigned long long>(sample.checksum));
}

void run_dom_parse(const char *name, const simdjson::padded_string &json,
                   const Options &options) {
  simdjson::dom::parser parser;
  auto function = [&](uint64_t &value) {
    simdjson::dom::element document;
    auto error = parser.parse(json).get(document);
    if (error) {
      fail("DOM parse failed: " + std::string(simdjson::error_message(error)));
    }
    value ^= static_cast<uint64_t>(document.type());
  };
  emit_result(name, "dom-parse", json.size(),
              measure(function, options.samples, options.duration_ms));
}

void run_dom_walk(const char *name, const simdjson::padded_string &json,
                  const Options &options) {
  simdjson::dom::parser parser;
  auto function = [&](uint64_t &value) {
    simdjson::dom::element document;
    auto error = parser.parse(json).get(document);
    if (error) {
      fail("DOM parse failed: " + std::string(simdjson::error_message(error)));
    }
    uint64_t sum = 0;
    uint64_t count = 0;
    error = walk_dom(document, sum, count);
    if (error) {
      fail("DOM walk failed: " + std::string(simdjson::error_message(error)));
    }
    value ^= sum ^ count;
  };
  emit_result(name, "dom-walk", json.size(),
              measure(function, options.samples, options.duration_ms));
}

void run_ondemand_walk(const char *name, const simdjson::padded_string &json,
                       const Options &options) {
  simdjson::ondemand::parser parser;
  auto function = [&](uint64_t &value) {
    auto document_result = parser.iterate(json);
    auto error = document_result.error();
    if (error) {
      fail("on-demand iterate failed: " +
           std::string(simdjson::error_message(error)));
    }
    auto &document = document_result.value_unsafe();
    simdjson::ondemand::object object;
    error = document.get_object().get(object);
    if (error) {
      fail("on-demand get_object failed: " +
           std::string(simdjson::error_message(error)));
    }
    uint64_t sum = 0;
    uint64_t count = 0;
    for (auto field_result : object) {
      simdjson::ondemand::field field;
      error = std::move(field_result).get(field);
      if (error) {
        fail("on-demand field failed: " +
             std::string(simdjson::error_message(error)));
      }
      std::string_view key;
      error = field.unescaped_key().get(key);
      if (error) {
        fail("on-demand key failed: " +
             std::string(simdjson::error_message(error)));
      }
      sum += key.size();
      ++count;
      auto &field_value = field.value();
      error = walk_ondemand(field_value, sum, count);
      if (error) {
        fail("on-demand walk failed: " +
             std::string(simdjson::error_message(error)));
      }
    }
    value ^= sum ^ count;
  };
  emit_result(name, "ondemand-walk", json.size(),
              measure(function, options.samples, options.duration_ms));
}

void run_message(const char *name, const simdjson::padded_string &json,
                 const Options &options) {
  run_dom_walk(name, json, options);
  run_dom_parse(name, json, options);
  run_ondemand_walk(name, json, options);
}

}  // namespace

int main(int argc, char **argv) {
  const Options options = parse_options(argc, argv);
  auto all_types = load_json(options.all_types_path);
  auto value_types = load_json(options.value_types_path);
  verify_input(all_types);
  verify_input(value_types);

  run_message("AllTypes_JSONDecode", all_types, options);
  run_message("ValueTypes_JSONDecode", value_types, options);
  return 0;
}

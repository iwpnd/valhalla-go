#include "valhalla/tyr/actor.h"
#include "valhalla/config.h"
#include <boost/property_tree/ptree.hpp>
#include <boost/property_tree/json_parser.hpp>
#include <memory>
#include <string>
#include <cstring>
#include <sstream>
#include <stdexcept>

// Helper to convert JSON string to boost::property_tree::ptree (C++ internal function)
boost::property_tree::ptree json_to_ptree(const char* json_str) {
  boost::property_tree::ptree config;
  std::stringstream ss(json_str);
  boost::property_tree::json_parser::read_json(ss, config);
  return config;
}

extern "C" {

// Forward declaration for the wrapper functions
typedef void* valhalla_actor_t;

// Create a new actor
valhalla_actor_t valhalla_actor_create(const char* config_json) {
  try {
    if (!config_json) {
      return nullptr;
    }

    // Parse JSON config to ptree
    auto config = json_to_ptree(config_json);

    // Create the actor
    auto* actor = new valhalla::tyr::actor_t(config, true);
    return reinterpret_cast<valhalla_actor_t>(actor);

  } catch (const std::exception& e) {
    // Log error but can't throw across C boundary
    return nullptr;
  }
}

// Destroy an actor
void valhalla_actor_destroy(valhalla_actor_t actor) {
  if (actor) {
    auto* cpp_actor = reinterpret_cast<valhalla::tyr::actor_t*>(actor);
    delete cpp_actor;
  }
}

// Helper to allocate and copy string for return to Go
char* allocate_string(const std::string& str) {
  char* result = static_cast<char*>(malloc(str.length() + 1));
  if (result) {
    std::strcpy(result, str.c_str());
  }
  return result;
}

// Route method
char* valhalla_actor_route(valhalla_actor_t actor, const char* request_json) {
  if (!actor || !request_json) {
    return nullptr;
  }

  try {
    auto* cpp_actor = reinterpret_cast<valhalla::tyr::actor_t*>(actor);
    std::string request_str(request_json);
    std::string result = cpp_actor->route(request_str);
    return allocate_string(result);
  } catch (const std::exception& e) {
    // Return error as JSON
    std::string error_json = R"({"error":")" + std::string(e.what()) + R"("})";
    return allocate_string(error_json);
  }
}

// Matrix method
char* valhalla_actor_matrix(valhalla_actor_t actor, const char* request_json) {
  if (!actor || !request_json) {
    return nullptr;
  }

  try {
    auto* cpp_actor = reinterpret_cast<valhalla::tyr::actor_t*>(actor);
    std::string request_str(request_json);
    std::string result = cpp_actor->matrix(request_str);
    return allocate_string(result);
  } catch (const std::exception& e) {
    std::string error_json = R"({"error":")" + std::string(e.what()) + R"("})";
    return allocate_string(error_json);
  }
}

// Isochrone method
char* valhalla_actor_isochrone(valhalla_actor_t actor, const char* request_json) {
  if (!actor || !request_json) {
    return nullptr;
  }

  try {
    auto* cpp_actor = reinterpret_cast<valhalla::tyr::actor_t*>(actor);
    std::string request_str(request_json);
    std::string result = cpp_actor->isochrone(request_str);
    return allocate_string(result);
  } catch (const std::exception& e) {
    std::string error_json = R"({"error":")" + std::string(e.what()) + R"("})";
    return allocate_string(error_json);
  }
}

// Locate method
char* valhalla_actor_locate(valhalla_actor_t actor, const char* request_json) {
  if (!actor || !request_json) {
    return nullptr;
  }

  try {
    auto* cpp_actor = reinterpret_cast<valhalla::tyr::actor_t*>(actor);
    std::string request_str(request_json);
    std::string result = cpp_actor->locate(request_str);
    return allocate_string(result);
  } catch (const std::exception& e) {
    std::string error_json = R"({"error":")" + std::string(e.what()) + R"("})";
    return allocate_string(error_json);
  }
}

// Height method
char* valhalla_actor_height(valhalla_actor_t actor, const char* request_json) {
  if (!actor || !request_json) {
    return nullptr;
  }

  try {
    auto* cpp_actor = reinterpret_cast<valhalla::tyr::actor_t*>(actor);
    std::string request_str(request_json);
    std::string result = cpp_actor->height(request_str);
    return allocate_string(result);
  } catch (const std::exception& e) {
    std::string error_json = R"({"error":")" + std::string(e.what()) + R"("})";
    return allocate_string(error_json);
  }
}

// Status method
char* valhalla_actor_status(valhalla_actor_t actor, const char* request_json) {
  if (!actor || !request_json) {
    return nullptr;
  }

  try {
    auto* cpp_actor = reinterpret_cast<valhalla::tyr::actor_t*>(actor);
    std::string request_str(request_json);
    std::string result = cpp_actor->status(request_str);
    return allocate_string(result);
  } catch (const std::exception& e) {
    std::string error_json = R"({"error":")" + std::string(e.what()) + R"("})";
    return allocate_string(error_json);
  }
}

// Free string allocated by C++
void valhalla_free_string(char* str) {
  if (str) {
    free(str);
  }
}

} // extern "C"
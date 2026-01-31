#ifndef VALHALLA_GO_WRAPPER_H
#define VALHALLA_GO_WRAPPER_H

#ifdef __cplusplus
extern "C" {
#endif

// Forward declarations for C wrapper functions
typedef void* valhalla_actor_t;

// Actor lifecycle functions
valhalla_actor_t valhalla_actor_create(const char* config_json);
void valhalla_actor_destroy(valhalla_actor_t actor);

// Routing functions
char* valhalla_actor_route(valhalla_actor_t actor, const char* request_json);
char* valhalla_actor_matrix(valhalla_actor_t actor, const char* request_json);
char* valhalla_actor_isochrone(valhalla_actor_t actor, const char* request_json);
char* valhalla_actor_locate(valhalla_actor_t actor, const char* request_json);
char* valhalla_actor_height(valhalla_actor_t actor, const char* request_json);
char* valhalla_actor_status(valhalla_actor_t actor, const char* request_json);

// Memory management
void valhalla_free_string(char* str);

#ifdef __cplusplus
}
#endif

#endif // VALHALLA_GO_WRAPPER_H
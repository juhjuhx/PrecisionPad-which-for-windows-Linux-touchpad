/* SPDX-License-Identifier: MIT
 * Adapted from enable-3fg-drag by Joao Driessen (2026).
 * https://github.com/joaodriessen/enable-3fg-drag
 * Upstream source blob: 747d4b33c2082510e97765ba44be521c05e860cb.
 * See LICENSE-upstream-linux. Changes: thread-safe symbol resolution,
 * minimal ABI declarations for building without libinput development headers.
 * This object does not link libinput; it requires its 1.28+ runtime API.
 */
#define _GNU_SOURCE
#include <dlfcn.h>
#include <pthread.h>
#include <stdio.h>
#include <stddef.h>
struct libinput;
struct libinput_event;
struct libinput_device;
/* Public libinput ABI constants: event DEVICE_ADDED=1, 3FG drag enabled=1. */
enum { DEVICE_ADDED=1, DRAG_3FG=1 };
static pthread_once_t once=PTHREAD_ONCE_INIT;
static struct libinput_event *(*next_event)(struct libinput *);
static int (*event_type)(struct libinput_event *);
static struct libinput_device *(*event_device)(struct libinput_event *);
static int (*finger_count)(struct libinput_device *);
static int (*enable_drag)(struct libinput_device *,int);
static const char *(*device_name)(struct libinput_device *);
static const char *(*status_string)(int);
static void resolve(void){
 next_event=dlsym(RTLD_NEXT,"libinput_get_event");
 event_type=dlsym(RTLD_NEXT,"libinput_event_get_type");
 event_device=dlsym(RTLD_NEXT,"libinput_event_get_device");
 finger_count=dlsym(RTLD_NEXT,"libinput_device_config_3fg_drag_get_finger_count");
 enable_drag=dlsym(RTLD_NEXT,"libinput_device_config_3fg_drag_set_enabled");
 device_name=dlsym(RTLD_NEXT,"libinput_device_get_name");
 status_string=dlsym(RTLD_NEXT,"libinput_config_status_to_str");
}
__attribute__((visibility("default")))
struct libinput_event *libinput_get_event(struct libinput *li){
 pthread_once(&once,resolve);
 if(!next_event)return NULL;
 struct libinput_event *event=next_event(li);
 if(event&&event_type&&event_device&&finger_count&&enable_drag&&event_type(event)==DEVICE_ADDED){
  struct libinput_device *dev=event_device(event);
  if(dev&&finger_count(dev)>=3){
   int status=enable_drag(dev,DRAG_3FG);
   const char *name=device_name?device_name(dev):NULL;
   const char *text=status_string?status_string(status):NULL;
   fprintf(stderr,"[precisionpad-native] %s: %s (%d)\n",name?name:"touchpad",text?text:"status",status);
  }
 }
 return event;
}

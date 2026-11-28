#include <assert.h>
#include <stdio.h>
struct libinput{int step;};struct libinput_event;
extern struct libinput_event *libinput_get_event(struct libinput *);
extern int fake_pad_state(void);extern int fake_mouse_state(void);
int main(void){struct libinput li={0};assert(fake_pad_state()==0);assert(libinput_get_event(&li));assert(fake_pad_state()==1);assert(libinput_get_event(&li));assert(fake_mouse_state()==0);assert(libinput_get_event(&li));assert(!libinput_get_event(&li));puts("native shim: device-add, non-touchpad pass-through, later event, EOF PASS");}

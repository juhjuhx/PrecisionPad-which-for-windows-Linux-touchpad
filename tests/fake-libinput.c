struct libinput{int step;};struct libinput_device{int fingers;int state;};struct libinput_event{int type;struct libinput_device *device;};
static struct libinput_device pad={3,0},mouse={0,0};static struct libinput_event events[]={{1,&pad},{1,&mouse},{2,&pad}};
struct libinput_event *libinput_get_event(struct libinput *li){return li->step<3?&events[li->step++]:0;}
int libinput_event_get_type(struct libinput_event *e){return e->type;}
struct libinput_device *libinput_event_get_device(struct libinput_event *e){return e->device;}
int libinput_device_config_3fg_drag_get_finger_count(struct libinput_device*d){return d->fingers;}
int libinput_device_config_3fg_drag_set_enabled(struct libinput_device*d,int state){d->state=state;return 0;}
const char *libinput_device_get_name(struct libinput_device*d){return d->fingers?"test pad":"test mouse";}
const char *libinput_config_status_to_str(int s){(void)s;return "Success";}
int fake_pad_state(void){return pad.state;}int fake_mouse_state(void){return mouse.state;}

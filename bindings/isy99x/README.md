# ISY99x Protocol Binding

ISY99/ISY994 are legacy gateways for the Insteon protocol. These are end of life and are no longer produced. This binding provides basic support for both devices but is limited to what ISY99 can handle supports. This includes discovery of devices, reading their status and controlling switches and dimmer actuators.

The intent of this binding is to be able to keep using old insteon devices that people still have laying around instead of throwing them out. 

For the future, the intent is to create a separate binding that uses a 3rd party maintained insteon library such as mqtt-insteon (python) for support of Insteon PLM's. In the interim this binding will remain operational.

## Status

This binding is functional. 

Capabilities:
1. basic configuration of insteon devices
2. control switches and dimmer nodes
3. subscribes to insteon events for status changes

Limitations:
1. no support for ISY scenes and programs
2. no support for ISY ZWave 
3. no support for energy management and environmental control

Support for other insteon devices such as power management could be added. The question is whether it is worth the effort and if there is any interest in this.


## Dependencies

This binding requires the use of an ISY99 or ISY99x INSTEON gateway device and a PLM device modem for connecting to the power net.
For testing this uses a simulation file.

## Configuration

Edit config/isy99.yaml with the ISY99 gateway address and login name/password. 
See config files in ./test as examples.

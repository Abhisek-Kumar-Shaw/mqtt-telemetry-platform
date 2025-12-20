#!/usr/bin/env python3
"""
Next Gen IoT Platform - MQTT Device Data Publisher
Publishes device telemetry data to MQTT broker
Simulates EC200 devices for testing and development
"""

import paho. mqtt.client as mqtt
import json
import time
import sys
import argparse
import random
from datetime import datetime
from typing import Dict, Any
import logging

# Configure logging
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s [%(levelname)s] %(message)s',
    datefmt='%Y-%m-%d %H:%M:%S'
)
logger = logging.getLogger(__name__)


class DeviceDataPublisher:
    """Publishes device telemetry to MQTT broker"""
    
    def __init__(self, broker:  str = "localhost", port: int = 1883, timeout: int = 60):
        """Initialize MQTT publisher"""
        self.broker = broker
        self.port = port
        self.timeout = timeout
        self.client = None
        self.connected = False
        
    def connect(self):
        """Connect to MQTT broker"""
        try: 
            self.client = mqtt. Client(client_id=f"nextgen_publisher_{int(time.time())}")
            self.client.on_connect = self._on_connect
            self.client.on_disconnect = self._on_disconnect
            self.client.on_publish = self._on_publish

            logger.info(f"🔗 Connecting to MQTT broker:  {self.broker}:{self.port}")
            self.client.connect(self.broker, self.port, keepalive=self.timeout)
            self.client.loop_start()
            
            # Wait for connection
            timeout_time = time.time() + 10
            while not self.connected and time.time() < timeout_time:
                time.sleep(0.1)
            
            if self.connected:
                logger.info(f"✅ Connected to MQTT broker")
                return True
            else:
                logger.error("❌ Connection timeout")
                return False
                
        except Exception as e:
            logger.error(f"❌ Connection failed: {e}")
            return False
    
    def _on_connect(self, client, userdata, flags, rc):
        """Callback when connected to MQTT broker"""
        if rc == 0:
            self.connected = True
        else:
            logger.error(f"❌ Connection failed with code {rc}")
    
    def _on_disconnect(self, client, userdata, rc):
        """Callback when disconnected from MQTT broker"""
        self.connected = False
        if rc != 0:
            logger.warning(f"⚠️  Unexpected disconnection: {rc}")
    
    def _on_publish(self, client, userdata, mid):
        """Callback when message is published"""
        logger.debug(f"📨 Message {mid} published")
    
    def publish(self, gateway_id: str, payload: Dict[str, Any]) -> bool:
        """Publish device data to MQTT"""
        try:
            topic = f"devices/{gateway_id}/telemetry"
            message = json.dumps(payload)
            
            result = self.client.publish(topic, message, qos=1)
            
            if result.rc == mqtt.MQTT_ERR_SUCCESS:
                logger.info(f"✅ Published to {topic}")
                return True
            else: 
                logger.error(f"❌ Publish failed: {result.rc}")
                return False
                
        except Exception as e:
            logger.error(f"❌ Publish error: {e}")
            return False
    
    def disconnect(self):
        """Disconnect from MQTT broker"""
        if self.client:
            self. client.loop_stop()
            self.client.disconnect()
            logger.info("🔌 Disconnected from MQTT broker")


class DevicePayloadBuilder:
    """Builds device telemetry payloads"""
    
    @staticmethod
    def build_payload(
        gateway_id: str,
        temp: float,
        humidity: float,
        voltage: float,
        current: float,
        ac_status: str = "ON",
        optimizer_mode: str = "OPTIMIZATION",
        comp_status: str = "COMPON"
    ) -> Dict[str, Any]:
        """Build a device telemetry payload matching real EC200 format"""
        
        timestamp = int(time.time())
        
        # Calculate derived values
        active_power = round(voltage * current * 0.95, 2)
        apparent_power = round(voltage * current, 2)
        
        return {
            "GatewayID": gateway_id,
            "Firmware_V": "NG. 1.4G.2.4.0",
            "meterID": "540640004996",
            "TimeStamp": str(timestamp),
            "OptimizerDetails": [
                {
                    "TimeStamp": str(timestamp),
                    "firmware_V": "N. I.S.2.2.4",
                    "RoomTemperature": round(temp, 2),
                    "RoomTempVoltage": round(1.5 + (temp / 100), 6),
                    "Humidity": round(humidity, 2),
                    "CoilTemperature": round(temp - 2, 2),
                    "CoilTempVoltage": round(1.6 + (temp / 100), 6),
                    "Ac_Status": ac_status,
                    "OptimizerID": "NGCSE6F7A9F8C0",
                    "OptimizerMode": optimizer_mode,
                    "CompStatus": comp_status
                }
            ],
            "Phases": {
                "Ph1": {
                    "Voltage": str(round(voltage, 2)),
                    "Current": str(round(current, 2)),
                    "ActivePower": str(active_power),
                    "PowerFactor": "0.95",
                    "ApparentPower": str(apparent_power)
                },
                "Ph2": {
                    "Voltage": "-nan",
                    "Current": "-nan",
                    "ActivePower": "-nan",
                    "PowerFactor": "-nan",
                    "ApparentPower": "-nan"
                },
                "Ph3":  {
                    "Voltage":  "-nan",
                    "Current":  "-nan",
                    "ActivePower": "-nan",
                    "PowerFactor": "-nan",
                    "ApparentPower": "-nan"
                }
            },
            "KVAH": str(round(220.0 + random.uniform(-5, 5), 2)),
            "KWH": str(round(200.0 + random.uniform(-10, 10), 2)),
            "PF": "0.95"
        }


def publish_single_message(args):
    """Publish a single message"""
    publisher = DeviceDataPublisher(args.broker, args.port)
    
    if not publisher.connect():
        logger.error("Failed to connect to MQTT broker")
        sys.exit(1)
    
    payload = DevicePayloadBuilder.build_payload(
        gateway_id=args.gateway,
        temp=args.temp,
        humidity=args.humidity,
        voltage=args.voltage,
        current=args.current,
        ac_status=args. ac_status,
        optimizer_mode=args.mode,
        comp_status=args.comp_status
    )
    
    logger.info(f"📊 Publishing single message:")
    logger.info(f"   Gateway:  {args.gateway}")
    logger.info(f"   Temperature: {args.temp}°C")
    logger.info(f"   Humidity: {args.humidity}%")
    logger.info(f"   Voltage: {args.voltage}V")
    logger.info(f"   Current: {args.current}A")
    logger.info(f"   AC Status: {args.ac_status}")
    logger.info(f"   Optimizer Mode:  {args.mode}")
    
    success = publisher.publish(args.gateway, payload)
    time.sleep(0.5)
    publisher.disconnect()
    
    sys.exit(0 if success else 1)


def publish_continuous(args):
    """Publish messages continuously"""
    publisher = DeviceDataPublisher(args.broker, args.port)
    
    if not publisher.connect():
        logger.error("Failed to connect to MQTT broker")
        sys.exit(1)
    
    logger.info(f"📡 Starting continuous publishing:")
    logger.info(f"   Duration: {args.duration} seconds")
    logger.info(f"   Interval: {args.interval} seconds")
    logger.info(f"   Gateway: {args.gateway}")
    logger.info("")
    
    start_time = time.time()
    message_count = 0
    
    try:
        while time.time() - start_time < args.duration:
            # Simulate varying sensor values (realistic fluctuations)
            temp = args.temp + random.uniform(-2, 2)
            humidity = args.humidity + random.uniform(-5, 5)
            voltage = args.voltage + random.uniform(-1, 1)
            current = args.current + random.uniform(-0.5, 0.5)
            
            # Ensure values stay within realistic bounds
            temp = max(15, min(40, temp))  # 15-40°C
            humidity = max(20, min(80, humidity))  # 20-80%
            voltage = max(220, min(250, voltage))  # 220-250V
            current = max(2, min(10, current))  # 2-10A
            
            payload = DevicePayloadBuilder.build_payload(
                gateway_id=args.gateway,
                temp=temp,
                humidity=humidity,
                voltage=voltage,
                current=current
            )
            
            if publisher.publish(args.gateway, payload):
                message_count += 1
                remaining = args.duration - (time.time() - start_time)
                logger.info(f"   Message {message_count} sent ({remaining:.0f}s remaining)")
            
            time.sleep(args.interval)
    
    except KeyboardInterrupt: 
        logger.info("\n⏸️  Interrupted by user")
    
    publisher.disconnect()
    
    elapsed = time.time() - start_time
    logger.info(f"✅ Published {message_count} messages in {elapsed:.1f} seconds")


def publish_multiple_devices(args):
    """Publish from multiple gateways"""
    publisher = DeviceDataPublisher(args.broker, args.port)
    
    if not publisher.connect():
        logger.error("Failed to connect to MQTT broker")
        sys.exit(1)
    
    # Define multiple gateways with different baseline values
    gateways = [
        ("860503071584405", "Gurugram Branch", 25.0, 60.0, 242.0, 5.0),
        ("860503071584406", "Mahendergarh Branch", 24.0, 58.0, 241.5, 4.8),
        ("860503071584407", "Sonipat Branch", 26.0, 62.0, 242.5, 5.2),
        ("860503071584408", "Delhi Branch", 23.0, 55.0, 240.0, 4.5),
        ("860503071584409", "Noida Branch", 27.0, 65.0, 243.0, 5.5),
    ]
    
    logger.info(f"📡 Starting multi-device publishing:")
    logger.info(f"   Total Gateways: {len(gateways)}")
    logger.info(f"   Messages per Gateway: {args.count}")
    logger.info(f"   Interval between rounds: {args.interval} seconds")
    logger.info("")
    
    message_count = 0
    
    try:
        for round_num in range(args.count):
            logger.info(f"📍 Round {round_num + 1}/{args.count}")
            
            for gateway_id, location, base_temp, base_humidity, base_voltage, base_current in gateways:
                # Add variation to simulate real sensor data
                temp = base_temp + random.uniform(-1, 1)
                humidity = base_humidity + random.uniform(-3, 3)
                voltage = base_voltage + random.uniform(-0.5, 0.5)
                current = base_current + random.uniform(-0.2, 0.2)
                
                # Ensure realistic bounds
                temp = max(15, min(40, temp))
                humidity = max(20, min(80, humidity))
                voltage = max(220, min(250, voltage))
                current = max(2, min(10, current))
                
                payload = DevicePayloadBuilder.build_payload(
                    gateway_id=gateway_id,
                    temp=temp,
                    humidity=humidity,
                    voltage=voltage,
                    current=current
                )
                
                if publisher.publish(gateway_id, payload):
                    message_count += 1
                    logger.info(f"   ✅ {gateway_id} ({location})")
                
                time.sleep(0.5)  # Small delay between messages
            
            logger.info("")
            
            # Wait between rounds
            if round_num < args.count - 1:
                logger.info(f"⏳ Waiting {args.interval}s before next round...")
                time.sleep(args.interval)
    
    except KeyboardInterrupt:
        logger.info("\n⏸️  Interrupted by user")
    
    publisher. disconnect()
    
    logger.info(f"✅ Published {message_count} total messages")
    logger.info(f"   - From {len(gateways)} gateways")
    logger.info(f"   - {message_count // len(gateways)} messages per gateway")


def main():
    """Main entry point"""
    parser = argparse.ArgumentParser(
        description="Next Gen IoT Platform - MQTT Device Data Publisher",
        formatter_class=argparse. RawDescriptionHelpFormatter,
        epilog="""
Examples:
  # Publish single message with default values
  python3 scripts/mqtt_publisher.py single

  # Publish single message with custom values
  python3 scripts/mqtt_publisher.py single --gateway 860503071584405 --temp 28.5 --humidity 55.0

  # Publish continuously for 60 seconds, every 5 seconds
  python3 scripts/mqtt_publisher.py continuous --duration 60 --interval 5

  # Publish from 5 different gateways, 10 messages each
  python3 scripts/mqtt_publisher.py multi --count 10

  # Use custom MQTT broker
  python3 scripts/mqtt_publisher.py single --broker 192.168.1.100 --port 1883

  # Monitor data flow (in separate terminal while publishing)
  docker exec -it iot-postgres psql -U iot_user -d iot_platform -c "SELECT COUNT(*) FROM gateway_telemetry;"
        """
    )
    
    # Global arguments
    parser.add_argument("--broker", default="localhost", help="MQTT broker host (default: localhost)")
    parser.add_argument("--port", type=int, default=1883, help="MQTT broker port (default: 1883)")
    
    subparsers = parser.add_subparsers(dest="command", help="Command to execute")
    
    # ============================================================
    # SINGLE MESSAGE COMMAND
    # ============================================================
    single_parser = subparsers. add_parser("single", help="Publish a single message")
    single_parser.add_argument("--gateway", default="860503071584405", help="Gateway ID (default: 860503071584405)")
    single_parser.add_argument("--temp", type=float, default=25.5, help="Temperature in °C (default: 25.5)")
    single_parser.add_argument("--humidity", type=float, default=60.0, help="Humidity in % (default:  60.0)")
    single_parser.add_argument("--voltage", type=float, default=242.25, help="Voltage in V (default: 242.25)")
    single_parser.add_argument("--current", type=float, default=5.0, help="Current in A (default: 5.0)")
    single_parser.add_argument("--ac-status", dest="ac_status", default="ON", help="AC Status:  ON or OFF (default: ON)")
    single_parser.add_argument("--mode", default="OPTIMIZATION", help="Optimizer mode (default: OPTIMIZATION)")
    single_parser.add_argument("--comp-status", dest="comp_status", default="COMPON", help="Compressor status (default: COMPON)")
    
    # ============================================================
    # CONTINUOUS COMMAND
    # ============================================================
    continuous_parser = subparsers.add_parser("continuous", help="Publish continuously at intervals")
    continuous_parser.add_argument("--gateway", default="860503071584405", help="Gateway ID (default:  860503071584405)")
    continuous_parser.add_argument("--temp", type=float, default=25.5, help="Base temperature in °C (default: 25.5)")
    continuous_parser.add_argument("--humidity", type=float, default=60.0, help="Base humidity in % (default: 60.0)")
    continuous_parser.add_argument("--voltage", type=float, default=242.25, help="Base voltage in V (default: 242.25)")
    continuous_parser.add_argument("--current", type=float, default=5.0, help="Base current in A (default: 5.0)")
    continuous_parser.add_argument("--duration", type=int, default=60, help="Duration in seconds (default:  60)")
    continuous_parser.add_argument("--interval", type=float, default=5, help="Interval between messages in seconds (default: 5)")
    
    # ============================================================
    # MULTIPLE DEVICES COMMAND
    # ============================================================
    multi_parser = subparsers.add_parser("multi", help="Publish from multiple gateways")
    multi_parser.add_argument("--count", type=int, default=10, help="Messages per gateway (default: 10)")
    multi_parser.add_argument("--interval", type=float, default=5, help="Interval between rounds in seconds (default: 5)")
    
    args = parser.parse_args()
    
    # Show help if no command provided
    if not args.command:
        parser. print_help()
        sys.exit(1)
    
    # Execute appropriate command
    if args.command == "single":
        publish_single_message(args)
    elif args.command == "continuous": 
        publish_continuous(args)
    elif args.command == "multi":
        publish_multiple_devices(args)


if __name__ == "__main__":
    main()
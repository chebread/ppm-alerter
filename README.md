# PPM Alerter

## Setting up tinygo for ESP8266
1. Install tinygo: `brew tap tinygo-org/tools && brew install tinygo`
3. `mkdir test`
4. `go mod init test && go mod tidy`
6. Install `TinyGo` VSC extension
7. Create `.vscode/settings.json` for tinygo
8. Add `TinyGo target` in Command paltte on VSC
9. Find your serial port: `ls /dev/tty.*` -> `/dev/tty.usbserial-FOO`
10. Compile & Upload by using tinygo: `tinygo flash -target=d1mini -port=/dev/tty.usbserial-FOO .`
10. Monitor by using tinygo: `tinygo monitor`

## Support Tinygo for Esp8266
- GPIO
    - 이것은 마이크로컨트롤러의 가장 기본이자 핵심적인 기능임. 'On/Off' 신호를 다룰 수 있음.
    - 프로젝트 예시:
        - LED 제어: LED를 켜고 끄거나, 신호등처럼 깜빡이게 만들기.
        - 버튼 입력 감지: 버튼을 눌렀을 때 특정 동작(예: LED 켜기)을 수행하기.
        - 릴레이 제어: 릴레이를 이용해 220V 가전제품(조명, 선풍기 등)을 켜고 끄기.
        - 디지털 센서 읽기: 움직임 감지 센서(PIR), 간단한 온/습도 센서(DHT11) 등 디지털 신호를 출력하는 센서의 값을 읽기.
- UART
    - 장치 간에 텍스트 데이터를 주고받는 기능임.
    - 프로젝트 예시:
        - PC와의 통신: 컴퓨터의 시리얼 모니터로 센서 값을 출력하거나, 컴퓨터에서 명령을 보내 보드를 제어하기.
        - GPS 모듈 연동: GPS 모듈에서 UART 통신으로 위치 데이터를 받아오기.
        - 다른 마이크로컨트롤러와 통신: 아두이노와 같은 다른 보드와 데이터를 주고받기.
- ADC
    - 'On/Off'가 아닌, 0부터 1023까지와 같은 연속적인 아날로그 값을 읽는 기능임.
    - 프로젝트 예시:
        - 가변 저항(조절 손잡이) 읽기: 손잡이를 돌리는 정도에 따라 LED의 깜빡이는 속도를 조절하기.
        - 아날로그 센서 읽기: 조도 센서(빛의 밝기), 토양 수분 센서, 사운드 센서(소리의 크기) 등 아날로그 값을 출력하는 다양한 센서의 값을 측정하기.
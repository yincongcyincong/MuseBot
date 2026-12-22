package utils

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/yincongcyincong/MuseBot/logger"
)

var (
	errNoVersionAndSize              = errors.New("no protocol version and header size byte")
	errNoTypeAndFlag                 = errors.New("no message type and specific flag byte")
	errNoSerializationAndCompression = errors.New("no serialization and compression method byte")
	errRedundantBytes                = errors.New("there are redundant bytes in data")
	errInvalidMessageType            = errors.New("invalid message type bits")
	errInvalidSerialization          = errors.New("invalid serialization bits")
	errInvalidCompression            = errors.New("invalid compression bits")
	errNoEnoughHeaderBytes           = errors.New("no enough header bytes")
	errReadEvent                     = errors.New("read event number")
	errReadSessionIDSize             = errors.New("read session ID size")
	errReadConnectIDSize             = errors.New("read connection ID size")
	errReadPayloadSize               = errors.New("read payload size")
	errReadSequence                  = errors.New("read sequence number")
	errReadErrorCode                 = errors.New("read error code")

	protocol = NewBinaryProtocol()

	wsWriteLock sync.Mutex
)

type (
	MsgType         int32
	MsgTypeFlagBits uint8

	VersionBits       uint8
	HeaderSizeBits    uint8
	SerializationBits uint8
	CompressionBits   uint8
)

const (
	MsgTypeInvalid MsgType = iota
	MsgTypeFullClient
	MsgTypeAudioOnlyClient
	MsgTypeFullServer
	MsgTypeAudioOnlyServer
	MsgTypeFrontEndResultServer
	MsgTypeError

	MsgTypeServerACK = MsgTypeAudioOnlyServer
)

func (t MsgType) String() string {
	switch t {
	case MsgTypeFullClient:
		return "FullClient"
	case MsgTypeAudioOnlyClient:
		return "AudioOnlyClient"
	case MsgTypeFullServer:
		return "FullServer"
	case MsgTypeAudioOnlyServer:
		return "AudioOnlyServer/ServerACK"
	case MsgTypeError:
		return "Error"
	case MsgTypeFrontEndResultServer:
		return "TtsFrontEndResult"
	default:
		return fmt.Sprintf("invalid message type: %d", t)
	}
}

const (
	MsgTypeFlagNoSeq       MsgTypeFlagBits = 0
	MsgTypeFlagPositiveSeq MsgTypeFlagBits = 0b1
	MsgTypeFlagLastNoSeq   MsgTypeFlagBits = 0b10
	MsgTypeFlagNegativeSeq MsgTypeFlagBits = 0b11
	MsgTypeFlagWithEvent   MsgTypeFlagBits = 0b100
)

const (
	Version1 VersionBits = (iota + 1) << 4
	Version2
	Version3
	Version4
)

const (
	HeaderSize4 HeaderSizeBits = iota + 1
	HeaderSize8
	HeaderSize12
	HeaderSize16
)

const (
	SerializationRaw    SerializationBits = 0
	SerializationJSON   SerializationBits = 0b1 << 4
	SerializationThrift SerializationBits = 0b11 << 4
	SerializationCustom SerializationBits = 0b1111 << 4
)

const (
	CompressionNone   CompressionBits = 0
	CompressionGzip   CompressionBits = 0b1
	CompressionCustom CompressionBits = 0b1111
)

var (
	msgTypeToBits = map[MsgType]uint8{
		MsgTypeFullClient:           0b1 << 4,
		MsgTypeAudioOnlyClient:      0b10 << 4,
		MsgTypeFullServer:           0b1001 << 4,
		MsgTypeAudioOnlyServer:      0b1011 << 4,
		MsgTypeFrontEndResultServer: 0b1100 << 4,
		MsgTypeError:                0b1111 << 4,
	}
	bitsToMsgType = make(map[uint8]MsgType, len(msgTypeToBits))

	serializations = map[SerializationBits]bool{
		SerializationRaw:    true,
		SerializationJSON:   true,
		SerializationThrift: true,
		SerializationCustom: true,
	}

	compressions = map[CompressionBits]bool{
		CompressionNone:   true,
		CompressionGzip:   true,
		CompressionCustom: true,
	}
)

func init() {
	for msgType, bits := range msgTypeToBits {
		bitsToMsgType[bits] = msgType
	}
}

type ContainsSequenceFunc func(MsgTypeFlagBits) bool

type CompressFunc func([]byte) ([]byte, error)

type readFunc func(*bytes.Buffer) error
type writeFunc func(*bytes.Buffer) error

func Unmarshal(data []byte, containsSequence ContainsSequenceFunc) (*Message, *BinaryProtocol, error) {
	var (
		buf      = bytes.NewBuffer(data)
		readSize int
	)

	versionSize, err := buf.ReadByte()
	if err != nil {
		return nil, nil, errNoVersionAndSize
	}
	readSize++

	prot := &BinaryProtocol{
		versionAndHeaderSize: versionSize,
		containsSequence:     containsSequence,
	}

	typeAndFlag, err := buf.ReadByte()
	if err != nil {
		return nil, nil, errNoTypeAndFlag
	}
	readSize++

	msg, err := NewMessageFromByte(typeAndFlag)
	if err != nil {
		return nil, nil, err
	}

	serializationCompression, err := buf.ReadByte()
	if err != nil {
		return nil, nil, errNoSerializationAndCompression
	}
	readSize++
	prot.serializationAndCompression = serializationCompression
	if _, ok := serializations[prot.Serialization()]; !ok {
		return nil, nil, fmt.Errorf("%w: %b", errInvalidSerialization, prot.Serialization())
	}
	if _, ok := compressions[prot.Compression()]; !ok {
		return nil, nil, fmt.Errorf("%w: %b", errInvalidCompression, prot.Compression())
	}

	if paddingSize := prot.HeaderSize() - readSize; paddingSize > 0 {
		if n, err := buf.Read(make([]byte, paddingSize)); err != nil || n < paddingSize {
			return nil, nil, fmt.Errorf("%w: %d", errNoEnoughHeaderBytes, n)
		}
	}

	readers, err := msg.readers(containsSequence)
	if err != nil {
		return nil, nil, err
	}
	for _, read := range readers {
		if err := read(buf); err != nil {
			return nil, nil, err
		}
	}

	if _, err := buf.ReadByte(); err != io.EOF {
		return nil, nil, errRedundantBytes
	}
	return msg, prot, nil
}

type Message struct {
	Type            MsgType
	typeAndFlagBits uint8

	Event     int32
	SessionID string
	ConnectID string
	Sequence  int32
	ErrorCode uint32
	Payload   []byte
}

func NewMessage(msgType MsgType, typeFlag MsgTypeFlagBits) (*Message, error) {
	bits, ok := msgTypeToBits[msgType]
	if !ok {
		return nil, fmt.Errorf("invalid message type: %d", msgType)
	}
	return &Message{
		Type:            msgType,
		typeAndFlagBits: bits + uint8(typeFlag),
	}, nil
}

func NewMessageFromByte(typeAndFlag byte) (*Message, error) {
	bits := typeAndFlag &^ 0b00001111
	msgType, ok := bitsToMsgType[bits]
	if !ok {
		return nil, fmt.Errorf("%w: %b", errInvalidMessageType, bits>>4)
	}
	return &Message{
		Type:            msgType,
		typeAndFlagBits: typeAndFlag,
	}, nil
}

func (m *Message) TypeFlag() MsgTypeFlagBits {
	return MsgTypeFlagBits(m.typeAndFlagBits &^ 0b11110000)
}

func (m *Message) writers(compress CompressFunc) (writers []writeFunc, _ error) {
	if compress != nil {
		payload, err := compress(m.Payload)
		if err != nil {
			return nil, fmt.Errorf("compress payload failed: %w", err)
		}
		m.Payload = payload
	}

	if containsSequence(m.TypeFlag()) {
		writers = append(writers, m.writeSequence)
	}

	if containsEvent(m.TypeFlag()) {
		writers = append(writers, m.writeEvent, m.writeSessionID)
	}

	writers = append(writers, m.writePayload)
	return writers, nil
}

func (m *Message) writeEvent(buf *bytes.Buffer) error {
	if err := binary.Write(buf, binary.BigEndian, m.Event); err != nil {
		return fmt.Errorf("write sequence number (%d): %w", m.Event, err)
	}
	return nil
}

func (m *Message) writeSessionID(buf *bytes.Buffer) error {
	switch m.Event {
	case 1, 2, 50, 51, 52:
		return nil
	}

	size := len(m.SessionID)
	if size > math.MaxUint32 {
		return fmt.Errorf("payload size (%d) exceeds max(uint32)", size)
	}
	if err := binary.Write(buf, binary.BigEndian, uint32(size)); err != nil {
		return fmt.Errorf("write payload size (%d): %w", size, err)
	}
	buf.WriteString(m.SessionID)
	return nil
}

func (m *Message) writeSequence(buf *bytes.Buffer) error {
	if err := binary.Write(buf, binary.BigEndian, m.Sequence); err != nil {
		return fmt.Errorf("write sequence number (%d): %w", m.Sequence, err)
	}
	return nil
}

func (m *Message) writeErrorCode(buf *bytes.Buffer) error {
	if err := binary.Write(buf, binary.BigEndian, m.ErrorCode); err != nil {
		return fmt.Errorf("write error code (%d): %w", m.ErrorCode, err)
	}
	return nil
}

func (m *Message) writePayload(buf *bytes.Buffer) error {
	size := len(m.Payload)
	if size > math.MaxUint32 {
		return fmt.Errorf("payload size (%d) exceeds max(uint32)", size)
	}
	if err := binary.Write(buf, binary.BigEndian, uint32(size)); err != nil {
		return fmt.Errorf("write payload size (%d): %w", size, err)
	}
	buf.Write(m.Payload)
	return nil
}

func (m *Message) readers(containsSequence ContainsSequenceFunc) (readers []readFunc, _ error) {

	switch m.Type {
	case MsgTypeFullClient, MsgTypeFullServer, MsgTypeFrontEndResultServer:

	case MsgTypeAudioOnlyClient:
		if containsSequence == nil || containsSequence(m.TypeFlag()) {
			readers = append(readers, m.readSequence)
		}

	case MsgTypeAudioOnlyServer:
		if containsSequence != nil && containsSequence(m.TypeFlag()) {
			readers = append(readers, m.readSequence)
		}

	case MsgTypeError:
		readers = append(readers, m.readErrorCode)

	default:
		return nil, fmt.Errorf("cannot deserialize message with invalid type: %d", m.Type)
	}

	if containsEvent(m.TypeFlag()) {
		readers = append(readers, m.readEvent, m.readSessionID, m.readConnectID)
	}

	readers = append(readers, m.readPayload)
	return readers, nil
}

func (m *Message) readEvent(buf *bytes.Buffer) error {
	if err := binary.Read(buf, binary.BigEndian, &m.Event); err != nil {
		return fmt.Errorf("%w: %v", errReadEvent, err)
	}
	return nil
}

func (m *Message) readSessionID(buf *bytes.Buffer) error {
	switch m.Event {
	case 1, 2, 50, 51, 52:
		return nil
	}

	var size uint32
	if err := binary.Read(buf, binary.BigEndian, &size); err != nil {
		return fmt.Errorf("%w: %v", errReadSessionIDSize, err)
	}

	if size > 0 {
		m.SessionID = string(buf.Next(int(size)))
	}
	return nil
}

func (m *Message) readConnectID(buf *bytes.Buffer) error {
	switch m.Event {
	case 50, 51, 52:
	default:
		return nil
	}

	var size uint32
	if err := binary.Read(buf, binary.BigEndian, &size); err != nil {
		return fmt.Errorf("%w: %v", errReadConnectIDSize, err)
	}

	if size > 0 {
		m.ConnectID = string(buf.Next(int(size)))
	}
	return nil
}

func (m *Message) readSequence(buf *bytes.Buffer) error {
	if err := binary.Read(buf, binary.BigEndian, &m.Sequence); err != nil {
		return fmt.Errorf("%w: %v", errReadSequence, err)
	}
	return nil
}

func (m *Message) readErrorCode(buf *bytes.Buffer) error {
	if err := binary.Read(buf, binary.BigEndian, &m.ErrorCode); err != nil {
		return fmt.Errorf("%w: %v", errReadErrorCode, err)
	}
	return nil
}

func (m *Message) readPayload(buf *bytes.Buffer) error {
	var size uint32
	if err := binary.Read(buf, binary.BigEndian, &size); err != nil {
		return fmt.Errorf("%w: %v", errReadPayloadSize, err)
	}

	if size > 0 {
		m.Payload = buf.Next(int(size))
	}
	if m.Type == MsgTypeFullClient || m.Type == MsgTypeFullServer || m.Type == MsgTypeError {
	}
	return nil
}

func ContainsSequence(bits MsgTypeFlagBits) bool {
	return bits&MsgTypeFlagPositiveSeq == MsgTypeFlagPositiveSeq || bits&MsgTypeFlagNegativeSeq == MsgTypeFlagNegativeSeq
}

func containsEvent(bits MsgTypeFlagBits) bool {
	return bits&MsgTypeFlagWithEvent == MsgTypeFlagWithEvent
}

func containsSequence(bits MsgTypeFlagBits) bool {
	return bits&MsgTypeFlagPositiveSeq == MsgTypeFlagPositiveSeq || bits&MsgTypeFlagNegativeSeq == MsgTypeFlagNegativeSeq
}

type BinaryProtocol struct {
	versionAndHeaderSize        uint8
	serializationAndCompression uint8

	containsSequence ContainsSequenceFunc
	compress         CompressFunc
}

func NewBinaryProtocol() *BinaryProtocol {
	b := new(BinaryProtocol)
	b.SetVersion(Version1)
	b.SetHeaderSize(HeaderSize4)
	b.SetSerialization(SerializationJSON)
	b.SetCompression(CompressionNone, nil)
	b.containsSequence = ContainsSequence
	return b
}

func (p *BinaryProtocol) Clone() *BinaryProtocol {
	clonedBinaryProtocal := new(BinaryProtocol)
	clonedBinaryProtocal.versionAndHeaderSize = p.versionAndHeaderSize
	clonedBinaryProtocal.serializationAndCompression = p.serializationAndCompression
	clonedBinaryProtocal.containsSequence = p.containsSequence
	clonedBinaryProtocal.compress = p.compress
	return clonedBinaryProtocal
}

func (p *BinaryProtocol) SetVersion(v VersionBits) {
	p.versionAndHeaderSize = (p.versionAndHeaderSize &^ 0b11110000) + uint8(v)
}

func (p *BinaryProtocol) Version() int {
	return int(p.versionAndHeaderSize >> 4)
}

func (p *BinaryProtocol) SetHeaderSize(s HeaderSizeBits) {
	p.versionAndHeaderSize = (p.versionAndHeaderSize &^ 0b00001111) + uint8(s)
}

func (p *BinaryProtocol) HeaderSize() int {
	return 4 * int(p.versionAndHeaderSize&^0b11110000)
}

func (p *BinaryProtocol) SetSerialization(s SerializationBits) {
	p.serializationAndCompression = (p.serializationAndCompression &^ 0b11110000) + uint8(s)
}

func (p *BinaryProtocol) Serialization() SerializationBits {
	return SerializationBits(p.serializationAndCompression &^ 0b00001111)
}

func (p *BinaryProtocol) SetCompression(c CompressionBits, f CompressFunc) {
	p.serializationAndCompression = (p.serializationAndCompression &^ 0b00001111) + uint8(c)
	p.compress = f
}

func (p *BinaryProtocol) Compression() CompressionBits {
	return CompressionBits(p.serializationAndCompression &^ 0b11110000)
}

func (p *BinaryProtocol) Marshal(msg *Message) ([]byte, error) {
	buf := new(bytes.Buffer)
	if err := p.writeHeader(buf, msg); err != nil {
		return nil, fmt.Errorf("write header: %w", err)
	}

	writers, err := msg.writers(p.compress)
	if err != nil {
		return nil, err
	}
	for _, write := range writers {
		if err := write(buf); err != nil {
			return nil, err
		}
	}
	return buf.Bytes(), nil
}

func (p *BinaryProtocol) writeHeader(buf *bytes.Buffer, msg *Message) error {
	return binary.Write(buf, binary.BigEndian, p.header(msg))
}

func (p *BinaryProtocol) header(msg *Message) []byte {
	header := []uint8{
		p.versionAndHeaderSize,
		msg.typeAndFlagBits,
		p.serializationAndCompression,
	}
	if padding := p.HeaderSize() - len(header); padding > 0 {
		header = append(header, make([]uint8, padding)...)
	}
	return header
}

type StartSessionPayload struct {
	ASR    ASRPayload    `json:"asr"`
	TTS    TTSPayload    `json:"tts"`
	Dialog DialogPayload `json:"dialog"`
}

type SayHelloPayload struct {
	Content string `json:"content"`
}

type ChatTTSTextPayload struct {
	Start   bool   `json:"start"`
	End     bool   `json:"end"`
	Content string `json:"content"`
}

type ASRPayload struct {
	Extra map[string]interface{} `json:"extra"`
}

type TTSPayload struct {
	Speaker     string      `json:"speaker"`
	AudioConfig AudioConfig `json:"audio_config"`
}

type AudioConfig struct {
	Channel    int    `json:"channel"`
	Format     string `json:"format"`
	SampleRate int    `json:"sample_rate"`
}

type DialogPayload struct {
	DialogID      string                 `json:"dialog_id"`
	BotName       string                 `json:"bot_name"`
	SystemRole    string                 `json:"system_role"`
	SpeakingStyle string                 `json:"speaking_style"`
	Location      *LocationInfo          `json:"location,omitempty"`
	Extra         map[string]interface{} `json:"extra"`
}

type LocationInfo struct {
	Longitude   float64 `json:"longitude"`
	Latitude    float64 `json:"latitude"`
	City        string  `json:"city"`
	Country     string  `json:"country"`
	Province    string  `json:"province"`
	District    string  `json:"district"`
	Town        string  `json:"town"`
	CountryCode string  `json:"country_code"`
	Address     string  `json:"address"`
}

type ChatTextQueryPayload struct {
	Content string `json:"content"`
}

type UsageResponse struct {
	Usage *Usage `json:"usage"`
}

type Usage struct {
	InputTextTokens   int `json:"input_text_tokens"`
	InputAudioTokens  int `json:"input_audio_tokens"`
	CachedTextTokens  int `json:"cached_text_tokens"`
	CachedAudioTokens int `json:"cached_audio_tokens"`
	OutputTextTokens  int `json:"output_text_tokens"`
	OutputAudioTokens int `json:"output_audio_tokens"`
}

func StartConnection(conn *websocket.Conn) error {
	msg, err := NewMessage(MsgTypeFullClient, MsgTypeFlagWithEvent)
	if err != nil {
		return fmt.Errorf("create StartSession request message: %w", err)
	}
	msg.Event = 1
	msg.Payload = []byte("{}")

	frame, err := protocol.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal StartConnection request message: %w", err)
	}

	if err := sendRequest(conn, frame); err != nil {
		return fmt.Errorf("send StartConnection request: %w", err)
	}

	mt, frame, err := conn.ReadMessage()
	if err != nil {
		return fmt.Errorf("read ConnectionStarted response: %w", err)
	}
	if mt != websocket.BinaryMessage && mt != websocket.TextMessage {
		return fmt.Errorf("unexpected Websocket message type: %d", mt)
	}

	msg, _, err = Unmarshal(frame, containsSequence)
	if err != nil {
		return fmt.Errorf("unmarshal ConnectionStarted response message: %w", err)
	}
	if msg.Type != MsgTypeFullServer {
		return fmt.Errorf("unexpected ConnectionStarted message type: %s", msg.Type)
	}
	if msg.Event != 50 {
		return fmt.Errorf("unexpected response event (%d) for StartConnection request", msg.Event)
	}

	return nil
}

func StartSession(conn *websocket.Conn, sessionID string, req *StartSessionPayload) error {
	payload, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("marshal StartSession request payload: %w", err)
	}

	msg, err := NewMessage(MsgTypeFullClient, MsgTypeFlagWithEvent)
	if err != nil {
		return fmt.Errorf("create StartSession request message: %w", err)
	}
	msg.Event = 100
	msg.SessionID = sessionID
	msg.Payload = payload

	frame, err := protocol.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal StartSession request message: %w", err)
	}

	if err := sendRequest(conn, frame); err != nil {
		return fmt.Errorf("send StartSession request: %w", err)
	}

	mt, frame, err := conn.ReadMessage()
	if err != nil {
		return fmt.Errorf("read SessionStarted response: %w", err)
	}
	if mt != websocket.BinaryMessage && mt != websocket.TextMessage {
		return fmt.Errorf("unexpected Websocket message type: %d", mt)
	}

	msg, _, err = Unmarshal(frame, containsSequence)
	if err != nil {
		return fmt.Errorf("unmarshal SessionStarted response message: %w", err)
	}
	if msg.Type != MsgTypeFullServer {
		return fmt.Errorf("unexpected SessionStarted message type: %s", msg.Type)
	}
	if msg.Event != 150 {
		return fmt.Errorf("unexpected response event (%d) for StartSession request", msg.Event)
	}
	var jsonData map[string]interface{}
	if err := json.Unmarshal(msg.Payload, &jsonData); err != nil {
		return fmt.Errorf("unmarshal SessionStarted response payload: %w", err)
	}
	return nil
}

func SendAudio(c *websocket.Conn, sessionID string, data []byte) error {
	protocol.SetSerialization(SerializationRaw)
	msg, err := NewMessage(MsgTypeAudioOnlyClient, MsgTypeFlagWithEvent)
	if err != nil {
		return err
	}
	msg.Event = 200
	msg.SessionID = sessionID
	msg.Payload = data

	frame, err := protocol.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal TaskRequest message: %w", err)
	}
	if err := sendRequest(c, frame); err != nil {
		return fmt.Errorf("send request: %w", err)
	}

	time.Sleep(20 * time.Millisecond)
	return nil
}

func SendAudioFromWav(ctx context.Context, c *websocket.Conn, sessionID string, content []byte) error {

	protocol.SetSerialization(SerializationRaw)

	sleepDuration := 20 * time.Millisecond
	bufferSize := 640
	curPos := 0
	for curPos < len(content) {
		if curPos+bufferSize >= len(content) {
			bufferSize = len(content) - curPos
		}
		msg, err := NewMessage(MsgTypeAudioOnlyClient, MsgTypeFlagWithEvent)
		if err != nil {
			return fmt.Errorf("create Task request message: %w", err)
		}
		msg.Event = 200
		msg.SessionID = sessionID
		msg.Payload = content[curPos : curPos+bufferSize]

		frame, err := protocol.Marshal(msg)
		if err != nil {
			return fmt.Errorf("marshal TaskRequest message: %w", err)
		}
		if err = sendRequest(c, frame); err != nil {
			return fmt.Errorf("send TaskRequest request: %w", err)
		}

		curPos += bufferSize
		if curPos < len(content) {
			select {
			case <-ctx.Done():
				return fmt.Errorf("context canceled during sleep: %w", ctx.Err())
			case <-time.After(sleepDuration):
			}
		}
	}
	return nil
}

const (
	sampleRate    = 24000
	bufferSeconds = 100
)

var (
	bufferLock sync.Mutex
	buffer     = make([]float32, 0, sampleRate*bufferSeconds)
	s16Buffer  = make([]int16, 0, sampleRate*bufferSeconds)
)

func ReceiveMessage(conn *websocket.Conn) (*Message, error) {
	mt, frame, err := conn.ReadMessage()
	if err != nil {
		return nil, err
	}
	if mt != websocket.BinaryMessage && mt != websocket.TextMessage {
		return nil, fmt.Errorf("unexpected Websocket message type: %d", mt)
	}

	msg, _, err := Unmarshal(frame, ContainsSequence)
	if err != nil {
		if len(frame) > 500 {
			frame = frame[:500]
		}
		return nil, fmt.Errorf("unmarshal response message: %w", err)
	}
	return msg, nil
}

func HandleIncomingAudio(data []byte) {
	sampleCount := len(data) / 2
	samples := make([]int16, sampleCount)
	for i := 0; i < sampleCount; i++ {
		bits := binary.LittleEndian.Uint16(data[i*2 : (i+1)*2])
		samples[i] = int16(bits)
	}
	bufferLock.Lock()
	defer bufferLock.Unlock()
	s16Buffer = append(s16Buffer, samples...)
	if len(buffer) > sampleRate*bufferSeconds {
		s16Buffer = s16Buffer[len(s16Buffer)-(sampleRate*bufferSeconds):]
	}
}

func SendSilenceAudio(c *websocket.Conn, sessionID string) error {
	silence := make([]byte, 320)
	protocol.SetSerialization(SerializationRaw)
	msg, err := NewMessage(MsgTypeAudioOnlyClient, MsgTypeFlagWithEvent)
	if err != nil {
		return err
	}
	msg.Event = 200
	msg.SessionID = sessionID
	msg.Payload = silence
	frame, err := protocol.Marshal(msg)
	if err != nil {
		return err
	}

	if err := sendRequest(c, frame); err != nil {
		return fmt.Errorf("send request: %w", err)
	}

	time.Sleep(10 * time.Millisecond)
	return nil
}

func sendRequest(conn *websocket.Conn, frame []byte) error {
	wsWriteLock.Lock()
	defer wsWriteLock.Unlock()
	if err := conn.WriteMessage(websocket.BinaryMessage, frame); err != nil {
		return fmt.Errorf("send SayHello request: %w", err)
	}
	return nil
}

func GetDialogUsage(data []byte) *UsageResponse {
	usage := &UsageResponse{}
	err := json.Unmarshal(data, &usage)
	if err != nil {
		logger.Error("unmarshal usage response fail", "err", err)
		return nil
	}

	return usage
}

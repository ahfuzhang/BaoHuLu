use std::fmt;

/// What went wrong while decoding.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[non_exhaustive]
pub enum ErrorKind {
    /// The input ended in the middle of a value.
    UnexpectedEof,
    /// A varint is longer than 10 bytes.
    VarintOverflow,
    /// Wire type 3/4 (groups) or 6/7.
    InvalidWireType,
    /// A length-delimited field extends past the end of its message.
    InvalidLength,
    /// A protobuf string field, or a JSON string, is not valid UTF-8.
    InvalidUtf8,
    /// Messages are nested deeper than [`crate::MAX_DEPTH`].
    DepthLimit,
    /// Malformed JSON syntax.
    Syntax,
    /// A JSON number (or numeric string) is malformed or out of range for the field type.
    InvalidNumber,
    /// A JSON string contains an invalid escape sequence.
    InvalidEscape,
    /// A JSON value has the wrong type for the field (e.g. a string where an object is expected).
    InvalidType,
    /// A `bytes` field holds invalid base64.
    InvalidBase64,
    /// Non-whitespace data after the top-level JSON value.
    TrailingData,
}

/// Decoding error: what went wrong and the byte offset in the input (best effort).
#[derive(Clone, Copy, PartialEq, Eq)]
pub struct Error {
    kind: ErrorKind,
    offset: usize,
}

impl Error {
    #[cold]
    #[inline(never)]
    pub fn new(kind: ErrorKind, offset: usize) -> Self {
        Error { kind, offset }
    }

    /// Readers record the address of the byte where the error was found; the top-level `decode`
    /// functions turn it into an offset from the start of the input.
    #[inline]
    pub(crate) fn rebase(mut self, base: *const u8) -> Self {
        self.offset = self.offset.wrapping_sub(base as usize);
        self
    }

    pub fn kind(&self) -> ErrorKind {
        self.kind
    }

    /// Byte offset in the input where the error was detected.
    pub fn offset(&self) -> usize {
        self.offset
    }
}

impl fmt::Debug for Error {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "Error({:?} at {})", self.kind, self.offset)
    }
}

impl fmt::Display for Error {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        let what = match self.kind {
            ErrorKind::UnexpectedEof => "unexpected end of input",
            ErrorKind::VarintOverflow => "varint overflow",
            ErrorKind::InvalidWireType => "invalid wire type",
            ErrorKind::InvalidLength => "invalid length",
            ErrorKind::InvalidUtf8 => "invalid UTF-8",
            ErrorKind::DepthLimit => "exceeded maximum nesting depth",
            ErrorKind::Syntax => "JSON syntax error",
            ErrorKind::InvalidNumber => "invalid number",
            ErrorKind::InvalidEscape => "invalid escape sequence",
            ErrorKind::InvalidType => "unexpected JSON value type",
            ErrorKind::InvalidBase64 => "invalid base64",
            ErrorKind::TrailingData => "trailing data after JSON value",
        };
        write!(f, "{what} at offset {}", self.offset)
    }
}

impl std::error::Error for Error {}

pub type Result<T> = std::result::Result<T, Error>;

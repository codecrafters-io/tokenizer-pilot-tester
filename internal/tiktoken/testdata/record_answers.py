"""Records answers from the real tiktoken for the Go port's tests.

Run with tiktoken and regex installed:

    python record_answers.py ../data > answers.json

The data folder must hold r50k_base.tiktoken and cl100k_base.tiktoken. The
decode_replace answers come from CPython's own UTF-8 decoder.
"""

import json
import random
import sys

import tiktoken
from tiktoken.load import load_tiktoken_bpe
from tiktoken_ext import openai_public

data_dir = sys.argv[1]

ENCODINGS = {}
for name, ctor in [("r50k_base", openai_public.r50k_base), ("cl100k_base", openai_public.cl100k_base)]:
    ranks = load_tiktoken_bpe(f"{data_dir}/{name}.tiktoken")
    specials = {
        "r50k_base": {"<|endoftext|>": 50256},
        "cl100k_base": {
            "<|endoftext|>": 100257,
            "<|fim_prefix|>": 100258,
            "<|fim_middle|>": 100259,
            "<|fim_suffix|>": 100260,
            "<|endofprompt|>": 100276,
        },
    }[name]
    import inspect, re as _re
    src = inspect.getsource(ctor)
    pat = openai_public.r50k_pat_str if name == "r50k_base" else _re.search(r'"pat_str": r"""(.*?)"""', src).group(1)
    ENCODINGS[name] = tiktoken.Encoding(name, pat_str=pat, mergeable_ranks=ranks, special_tokens=specials)

rng = random.Random(20261215)

ATOMS = (
    list("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
    + ["é", "ß", "ñ", "你", "好", "²", "½", "'", "'s", "'t", "'ll", "'re", "'ve", "'LL", "'S", "'D", "'M", "'T", "'VE", "'Re"]
    + list(".,!?-_()$#@:;\"") + [" ", " ", " ", "  ", "   ", "\t", "\n", "\n\n", "\r\n", "\r", " ", "　", "😀", "ſ", "\u0085", "\x0b"]
)
WORDS = ["hello", "world", "dog", "cat", "pay", "today", "I", "you", "They", "naïve", "café", "über", "東京", "1234567", "300", "42", "2024"]


def fuzz_text():
    parts = []
    for _ in range(rng.randint(1, 25)):
        parts.append(rng.choice(ATOMS) if rng.random() < 0.7 else rng.choice(WORDS))
    return "".join(parts)


LITERALS = [
    "hello world", "hello <|endoftext|>", "rer", "'rer", "today\n ", "today\n \n", "today\n  \n", " \x850", "👍", "",
    "dog. I'll pay 300!", "I'ſx 'Ll'VEry", "I'LL pay 1234567", "  hello   world  ", "\n\n  \n x", "a\r\n\r\nb",
] + ["0" * n for n in range(1, 18)]

answers = {"encode_ordinary": [], "encode": [], "single_piece": [], "decode_replace": []}

for name, enc in ENCODINGS.items():
    texts = LITERALS + [fuzz_text() for _ in range(3000)]
    for text in texts:
        answers["encode_ordinary"].append({"encoding": name, "text": text, "ids": enc.encode_ordinary(text)})

    specials = sorted(enc.special_tokens_set)
    for _ in range(400):
        pieces = [fuzz_text() if rng.random() < 0.6 else rng.choice(specials) for _ in range(rng.randint(1, 6))]
        text = "".join(pieces)
        allowed_choice = rng.choice(["all", "none", "some"])
        allowed = "all" if allowed_choice == "all" else ([] if allowed_choice == "none" else rng.sample(specials, rng.randint(1, len(specials))))
        disallowed = rng.choice(["all", "none"])
        kwargs = {"allowed_special": allowed if allowed == "all" else set(allowed), "disallowed_special": "all" if disallowed == "all" else ()}
        entry = {"encoding": name, "text": text, "allowed": allowed, "disallow_all": disallowed == "all"}
        try:
            entry["ids"] = enc.encode(text, **kwargs)
        except ValueError as e:
            entry["error"] = str(e).split("\n")[0]
        answers["encode"].append(entry)

    for _ in range(500):
        piece = "".join(rng.choice(WORDS + list("abcdefghij ")) for _ in range(rng.randint(1, 4)))
        answers["single_piece"].append({"encoding": name, "piece": piece, "ids": enc._encode_single_piece(piece)})

# Custom vocabularies: all 256 bytes in a shuffled order, plus random tokens over a small alphabet.
custom_vocabs = []
for v in range(30):
    singles = list(range(256))
    rng.shuffle(singles)
    tokens = [bytes([b]) for b in singles]
    seen = set(tokens)
    while len(tokens) < 256 + 40:
        t = bytes(rng.choice(b"abcd") for _ in range(rng.randint(2, 5)))
        if t not in seen:
            seen.add(t)
            tokens.append(t)
    ranks = {t: i for i, t in enumerate(tokens)}
    enc = tiktoken.Encoding(f"custom{v}", pat_str=r"\S+", mergeable_ranks=ranks, special_tokens={})
    pieces = []
    for _ in range(60):
        piece = "".join(rng.choice("abcd") for _ in range(rng.randint(1, 14)))
        pieces.append({"piece": piece, "ids": enc._encode_single_piece(piece)})
    custom_vocabs.append({"tokens": [list(t) for t in tokens], "pieces": pieces})
answers["custom_vocabs"] = custom_vocabs

BYTE_ATOMS = [b"a", b" ", b"\xe4", b"\xbd", b"\xa0", b"\xf0", b"\x9f", b"\x98", b"\x80", b"\xc3", b"\xa9", b"\xed", b"\xc0", b"\xf4", b"\x90", b"\xff", b"\xe0", b"\xef\xbf\xbd"]
for _ in range(3000):
    data = b"".join(rng.choice(BYTE_ATOMS) for _ in range(rng.randint(0, 12)))
    answers["decode_replace"].append({"bytes": list(data), "text": data.decode("utf-8", errors="replace")})
for _ in range(1000):
    data = bytes(rng.randrange(256) for _ in range(rng.randint(0, 10)))
    answers["decode_replace"].append({"bytes": list(data), "text": data.decode("utf-8", errors="replace")})

json.dump(answers, sys.stdout, ensure_ascii=True, separators=(",", ":"))

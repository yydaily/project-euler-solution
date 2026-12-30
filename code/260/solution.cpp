#include <cstdint>
#include <iostream>

constexpr int N = 1000;
using Word = std::uint64_t;

struct Row {
    Word words[N / 64 + 2]{};  // One zero word for windows crossing the end.

    void set(int i) { words[i / 64] |= Word{1} << (i % 64); }

    Word window(int start) const {
        int i = start / 64, shift = start % 64;
        if (!shift) return words[i];
        return (words[i] >> shift) | (words[i + 1] << (64 - shift));
    }
};

Row pairs[N + 1], fixed[N + 1], byGap[N + 1], triples[N + 1];

void mark(int a, int b, int c) {
    pairs[a].set(b);
    fixed[c].set(b - a);
    byGap[b - a].set(c);
}

int main() {
    long long total = 0;
    for (int x = 0; x <= N; ++x) {
        for (int y = x; y <= N; ++y) {
            if (pairs[x].window(y) & 1) continue;
            int gap = y - x;
            for (int start = y; start <= N; start += 64) {
                // Bit i represents the candidate z = start + i.
                Word blocked = pairs[x].window(start) | pairs[y].window(start)
                             | fixed[x].window(start - y) | fixed[y].window(start - x)
                             | byGap[gap].window(start) | triples[gap].window(start - x);
                Word available = ~blocked;
                if (!available) continue;
                int z = start;
                while (!(available & 1)) {
                    available >>= 1;
                    ++z;
                }
                if (z > N) break;
                total += x + y + z;
                mark(x, y, z);
                mark(x, z, y);
                mark(y, z, x);
                triples[gap].set(z - x);
                break;  // Larger z can move to this losing position.
            }
        }
    }
    std::cout << total << '\n';
}

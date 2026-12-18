#include <iostream>

long long term(int v, long long index) {
    // Before 2v+2 the odd terms are v, v+2, ..., 2v+1.
    int ones = (v + 3) / 2;
    if (index == 1) return 2;
    if (index <= ones + 1) return v + 2 * (index - 2);
    if (index == ones + 2) return 2 * v + 2;

    // The only even terms are 2 and 2v+2 (Schmerl and Spiegel).
    int mask = (1 << (v + 1)) - 1;
    int initial = (1 << ones) - 1;
    int state = initial;
    auto advance = [&]() {
        int bit = (state ^ (state >> v)) & 1;
        state = ((state << 1) & mask) | bit;
        return bit;
    };
    int steps = 0, hits = 0;
    do {
        hits += advance();
        ++steps;
    } while (state != initial);

    long long offset = index - ones - 3;
    long long value = 2 * v + 1 + 2LL * steps * (offset / hits);
    offset %= hits;
    while (offset >= 0) {
        value += 2;
        offset -= advance();
    }
    return value;
}

int main() {
    long long total = 0;
    for (int v = 5; v <= 21; v += 2) total += term(v, 100000000000LL);
    std::cout << total << '\n';
}

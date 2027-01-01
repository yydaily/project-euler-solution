#include <iostream>
#include <algorithm>
#include <vector>
const long long limit = 1000000000000LL, mod = 1234567891;

long long power(int e) {
    long long x = 1;
    while (e-- > 0) x *= 10;
    return x;
}

// Return the greatest necklace <= x, packed with its block length.
long long floorBlock(long long x) {
    int digits[12];
    while (true) {
        long long y = x;
        for (int j = 11; j >= 0; --j) {
            digits[j] = y%10;
            y /= 10;
        }
        int p = 1, j = 1;
        for (; j < 12; ++j) {
            if (digits[j] < digits[j-p]) break;
            if (digits[j] > digits[j-p]) p = j+1;
        }
        if (j == 12 && 12%p == 0) return x*16+p;
        long long step = power(12-j);
        x = x/step*step-1;
    }
}

long long key(long long x) {
    long long y = x, best = x, place = limit/10;
    int shift = 0, period = 12;
    for (int i = 1; i < 12; ++i) {
        y = y%place*10 + y/place;
        if (y == x) {
            period = i;
            break;
        }
        if (y < best) {
            best = y;
            shift = i;
        }
    }

    if (x == limit-1) return limit*12;
    if (shift == 0) return best*12;
    long long scale = power(shift);
    if (best%scale != scale-1) return best*12 + period-shift;
    if (best == scale-1) return limit*12 + 12-shift;

    int offset = -shift;
    if (period == 12) best -= scale-1;
    while (offset < 0) {
        long long block = floorBlock(best-1);
        best = block/16;
        offset += block%16;
    }
    return best*12 + offset;
}

long long solve(int n) {
    std::vector<short> high(n);
    std::vector<long long> data(n);
    int ends[4096] = {}, pos[4096];
    long long x = 0;
    for (int i = 0; i < n; ++i) {
        x = (920461*x + 800217387569LL) % limit;
        long long order = key(x);
        high[i] = (short)(order >> 32);
        data[i] = ((order & 0xffffffffLL) << 31) | (x % mod);
        ++ends[high[i]];
    }

    // Partition by the top 12 bits in place.
    int start = 0, largest = 0;
    for (int b = 0; b < 4096; ++b) {
        largest = std::max(largest, ends[b]);
        pos[b] = start;
        start += ends[b];
        ends[b] = start;
    }
    for (int b = 0; b < 4096; ++b) {
        while (pos[b] < ends[b]) {
            int i = pos[b], j = pos[high[i]]++;
            std::swap(high[i], high[j]);
            std::swap(data[i], data[j]);
        }
    }

    // Reuse a buffer as large as the largest bucket for four stable byte passes.
    std::vector<long long> tmp(largest);
    start = 0;
    for (int end : ends) {
        if (end == start) continue;
        long long *src = data.data()+start, *dst = tmp.data();
        for (int shift = 31; shift < 63; shift += 8) {
            int freq[256] = {};
            for (int i = 0; i < end-start; ++i)
                ++freq[(int)((src[i] >> shift) & 255)];
            int offset = 0;
            for (int j = 0; j < 256; ++j) {
                int size = freq[j];
                freq[j] = offset;
                offset += size;
            }
            for (int i = 0; i < end-start; ++i) {
                long long v = src[i];
                int j = (int)((v >> shift) & 255);
                dst[freq[j]++] = v;
            }
            std::swap(src,dst);
        }
        start = end;
    }

    long long total = 0;
    for (int i = 0; i < n; ++i)
        total = (total + (i+1LL)*(data[i] & 0x7fffffff)) % mod;
    return total;
}

int main() {
    std::cout << solve(10000000) << '\n';
}

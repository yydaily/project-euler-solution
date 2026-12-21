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
    std::vector<std::pair<long long, int>> items(n);
    long long x = 0;
    for (int i = 0; i < n; ++i) {
        x = (920461*x + 800217387569LL) % limit;
        items[i] = {key(x), int(x%mod)};
    }
    std::sort(items.begin(), items.end());
    long long total = 0;
    for (int i = 0; i < n; ++i)
        total = (total + (i+1LL)*items[i].second) % mod;
    return total;
}

int main() {
    std::cout << solve(10000000) << '\n';
}

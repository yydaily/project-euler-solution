#include <iostream>
#include <vector>
#include <stdexcept>

int mask(long long x, int base) {
    int bits = 0;
    while (x > 0) {
        bits |= 1 << (int)(x%base);
        x /= base;
    }
    return bits;
}

void search(int n, long long x, int unused, const std::vector<int>& table, long long result[]) {
    if (unused != 0) {
        int left = __builtin_popcount(unused);
        if (n%2 == 0 && 3 <= left && left <= 5) {
            // The low base-(n-1) digits include a forced zero.
            long long width = 1, unit = 1;
            for (int i = 0; i < left; i++) {
                width *= n;
                unit *= n-1;
            }
            long long hi = ((x+1)*width-1)/unit;
            bool possible = false;
            for (long long h = x*width/unit; h <= hi; h++) {
                int missing = (1 << (n-1))-2;
                for (long long q = h; q; q /= table.size())
                    missing &= ~table[q%table.size()];
                if (__builtin_popcount(missing) < left) {
                    possible = true;
                    break;
                }
            }
            if (!possible) return;
        }
        for (int choices = unused; choices != 0 && result[0] > 0; choices &= choices-1) {
            int digit = __builtin_ctz(choices);
            search(n, x*n + digit, unused ^ (1 << digit), table, result);
        }
        return;
    }
    // For even n, base n-1 already has a zero in the units place.
    int b = n-1, size = (int)table.size();
    int bits = 1;
    if (n%2 == 0) {
        for (long long q = x/b; q > 0; q /= size)
            bits |= table[(int)(q%size)];
    } else {
        bits = mask(x, b);
    }
    if (bits != (1 << b)-1) return;
    for (int base = n-2; base >= 2; --base)
        if (mask(x, base) != (1 << base)-1) return;
    --result[0];
    result[1] += x;
}

long long solve(int n, int count) {
    int b = n-1, size = b*b*b*b;
    std::vector<int> table(size);
    for (int i = 0; i < size; ++i) table[i] = mask(i, b);
    long long result[] = {count, 0};
    for (int first = 1; first < n; ++first)
        search(n, first, ((1 << n)-1) ^ (1 << first), table, result);
    if (result[0] != 0) throw std::runtime_error("need longer numbers");
    return result[1];
}

int main() {
    std::cout << solve(12, 10) << '\n';
}

#include <algorithm>
#include <iostream>
#include <vector>

int longest(int n) {
    if (n == 1) return 1;
    int reduced = n;
    while (reduced % 3 == 0) reduced /= 3;
    if (reduced == 1) {
        // For powers of three the whole horizontal cycle is optimal.
        int length = 1;
        for (int x = 2; x != 1; x = 2 * x % n) ++length;
        return length;
    }
    int prefix = 0;
    for (int p = 2; p <= 3; ++p) {
        int e = 0;
        for (int m = n; m % p == 0; m /= p) ++e;
        prefix = std::max(prefix, e);
    }
    std::vector<long long> keys(n + prefix);
    int size = 0, x = 1 % n, y = x;
    while (size < n + prefix) {
        long long key = static_cast<long long>(x) * n + y;
        if (size > prefix && key == keys[prefix]) break;
        keys[size++] = key;
        x = 2 * x % n;
        y = 3 * y % n;
    }
    std::sort(keys.begin(), keys.begin() + size);

    // Reuse the consumed prefix for the nondecreasing subsequence tails.
    int len = 0;
    for (int i = 0; i < size; ++i) {
        long long value = keys[i] % n;
        int lo = 0, hi = len;
        while (lo < hi) {
            int mid = (lo + hi) / 2;
            if (keys[mid] <= value) lo = mid + 1;
            else hi = mid;
        }
        keys[lo] = value;
        if (lo == len) ++len;
    }
    return len;
}

int main() {
    int sum = 0;
    for (int k = 1; k <= 30; ++k) sum += longest(k * k * k * k * k);
    std::cout << sum << '\n';
}

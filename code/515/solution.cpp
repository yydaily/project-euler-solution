#include <iostream>
#include <vector>
#include <algorithm>

std::vector<bool> sieve(int start, int length) {
    std::vector<bool> composite(length);
    for (int d = 2; d*d < start+length; d++) {
        int first = std::max(d*d, (start+d-1)/d*d);
        for (int i = first-start; i < length; i += d) composite[i] = true;
    }
    return composite;
}

long long inverse(long long x, long long p) {
    long long a = 1, b = 0, y = p;
    while (y != 0) {
        long long q = x/y, r = x%y, next = a-q*b;
        x = y;
        y = r;
        a = b;
        b = next;
    }
    return a < 0 ? a+p : a;
}

long long solve(int start, int length, int k) {
    auto composite = sieve(start, length);
    long long total = 0;
    for (int i = 0; i < length; i++)
        if (!composite[i]) total += inverse(k-1, start+i);
    return total;
}

int main() {
    std::cout << solve(1000000000, 100000, 100000) << '\n';
}

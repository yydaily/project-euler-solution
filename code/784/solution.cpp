#include <iostream>
#include <vector>
#include <iomanip>

long long inverse(long long a, long long m) {
    long long x = 1, y = 0, b = m;
    while (b != 0) {
        long long q = a/b, r = a%b, next = x-q*y;
        a = b;
        b = r;
        x = y;
        y = next;
    }
    return (x%m + m)%m;
}

long long solve(int n) {
    int limit = (n-1)/2;
    std::vector<int> factor(limit+1);
    for (int i = 1; i <= limit; ++i) factor[i] = i;
    for (int p = 2; p*p <= limit; ++p)
        if (factor[p] == p)
            for (int j = p*p; j <= limit; j += p) factor[j] = p;

    long long total = 0;
    long long roots[256];
    for (int d = 1; d <= limit; ++d) {
        roots[0] = d == 1 ? 1 : 0;
        int length = 1, left = d;
        long long base = 1;
        while (left > 1) {
            int p = factor[left];
            long long power = 1;
            while (left % p == 0) {
                power *= p;
                left /= p;
            }
            int ways = p != 2 || power == 4 ? 2 : (power == 2 ? 1 : 4);
            long long inv = inverse(base, power);
            for (int i = 0; i < length; ++i) {
                long long x = roots[i];
                for (int j = 0; j < ways; ++j) {
                    long long target = (j%2 == 0 ? 1 : -1) + (j/2)*(power/2);
                    long long shift = ((target-x)*inv % power + power) % power;
                    roots[i+j*length] = x + base*shift;
                }
            }
            length *= ways;
            base *= power;
        }
        for (int i = 0; i < length; ++i) {
            long long first = 2*d + roots[i];
            if (first > n) continue;
            long long c = (n-first)/d + 1, tri = c*(c-1)/2;
            total += c*((first*first-1)/d) + 2*first*tri + d*tri*(2*c-1)/3;
        }
    }
    return total;
}

int main() {
    std::cout << solve(2000000) << '\n';
}

#include <iostream>
#include <vector>

long long power(long long a, long long e, long long mod) {
    long long r = 1;
    for (; e > 0; e >>= 1) {
        if ((e & 1) != 0) r = r * a % mod;
        a = a * a % mod;
    }
    return r;
}

long long contribution(long long p, long long n) {
    int d = 1;
    if (p % 3 == 1) d *= 3;
    if (p % 5 == 1) d *= 5;
    long long g = 1;
    if (d > 1) {
        // Find an element of exact order d.
        for (long long a = 2; ; a++) {
            g = power(a, (p - 1) / d, p);
            if (g != 1 && (d != 15 || (power(g, 3, p) != 1 && power(g, 5, p) != 1))) break;
        }
    }
    long long count = 0, x = 1;
    for (int i = 0; i < d; i++) {
        count += (n + x) / p;
        x = x * g % p;
    }
    return count * p;
}

int main() {
    int limit = 100000000;
    // Index i represents the odd number 2*i + 1.
    int size = (limit + 1) / 2;
    std::vector<bool> composite(size);
    for (int p = 3; p * p <= limit; p += 2)
        if (!composite[p / 2])
            for (int i = p * p / 2; i < size; i += p) composite[i] = true;
    long long sum = contribution(2, 100000000000LL);
    for (int p = 3; p <= limit; p += 2)
        if (!composite[p / 2]) sum += contribution(p, 100000000000LL);
    std::cout << (sum) << '\n';
}

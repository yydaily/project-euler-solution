#include <iostream>
#include <vector>
#include <cmath>

long long pairs(long long x) {
    int limit = (int)std::sqrt(x);
    long long total = 0;
    for (int a = 2; a <= limit; a += 2) {
        int b = (int)std::sqrt(x-(long long)a*a);
        total += (b+1)/2;
    }
    return total;
}

long long solve(long long n) {
    int limit = (int)std::sqrt(n/5);
    int size = limit/2+1;
    // 2 is the unvisited marker, distinct from every Mobius value.
    std::vector<signed char> mu(size, 2);
    mu[0] = 1;

    // Index i represents 2*i+1.
    for (int p = 3; p <= limit; p += 2) {
        if (mu[p/2] != 2) continue;
        for (int i = p/2; i < size; i += p) {
            mu[i] = (mu[i] == 2 ? -1 : -mu[i]);
        }
        long long square = (long long)p*p;
        for (long long i = square/2; i < size; i += square) mu[(int)i] = 0;
    }
    long long total = 0, last = 0, count = 0;
    for (int d = 1; d <= limit; d += 2) {
        if (mu[d/2] == 0) continue;
        long long x = n/((long long)d*d);
        if (x != last) {
            last = x;
            count = pairs(x);
        }
        total += mu[d/2]*count;
    }
    return total;
}

int main() {
    std::cout << solve(3141592653589793LL) << '\n';
}

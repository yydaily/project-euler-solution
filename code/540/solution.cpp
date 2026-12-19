#include <iostream>
#include <vector>
#include <cmath>

long long pairs(long long x) {
    int limit = (int)std::sqrt(x/2);
    long long total = 0;
    for (int a = 1; a <= limit; ++a) {
        int b = (int)std::sqrt(x-(long long)a*a);
        total += (b-a+1)/2;
    }
    return total;
}

long long solve(long long n) {
    int limit = (int)std::sqrt(n/5);
    int size = limit/2+1;
    std::vector<signed char> mu(size, 1);
    std::vector<bool> composite(size);

    // Index i represents 2*i+1.
    for (int p = 3; p <= limit; p += 2) {
        if (composite[p/2]) continue;
        for (int i = p/2; i < size; i += p) {
            mu[i] = (-mu[i]);
            composite[i] = true;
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

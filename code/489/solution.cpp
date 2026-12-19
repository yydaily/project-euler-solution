#include <iostream>
#include <vector>
#include <algorithm>

long long inverse(long long a, long long m) {
    long long x = 1, y = 0;
    while (m != 0) {
        long long q = a/m, r = a%m, z = x-q*y;
        a = m;
        m = r;
        x = y;
        y = z;
    }
    return x;
}

long long cube(long long n, long long mod) {
    n %= mod;
    return n*n%mod*n%mod;
}

long long first(long long a, long long b) {
    int primes[] = {2,3,5,7,11,13,17};
    long long step = a*a*a*a*a*a+27*b*b;
    for (int p : primes)
        if (6*a%p == 0)
            while (step%p == 0) step /= p;
    long long root = -(a*a*a+3*b)*inverse(2*a*a,step)%step;
    std::vector<long long> roots{(root+step)%step};


    // At each exceptional prime keep all lifts attaining the highest power.
    for (int p : primes) {
        if (6*a%p != 0) continue;
        for (long long power = p; ; power *= p) {
            std::vector<long long> lifted;
            for (long long r : roots) {
                for (long long x = r; x < r+p*step; x += step) {
                    if ((cube(x,power)+b)%power == 0 && (cube(x+a,power)+b)%power == 0)
                        lifted.push_back(x);
                }
            }
            if (lifted.empty()) break;
            roots.swap(lifted);
            step *= p;
        }
    }
    return *std::min_element(roots.begin(), roots.end());
}

long long solve() {
    long long total = 0;
    for (int a = 1; a <= 18; a++)
        for (int b = 1; b <= 1900; b++) total += first(a,b);
    return total;
}

int main() {
    std::cout << solve() << '\n';
}

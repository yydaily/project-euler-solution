#include <iostream>
#include <cmath>

long long root(long long n) {
    long long r = (long long)std::sqrt(n);
    if (r*r > n) --r;
    if ((r+1)*(r+1) <= n) ++r;
    return r;
}

long long solve(long long n) {
    long long total = 2*root(n);
    for (long long y = 1; 163*y*y <= 4*n; ++y) {
        long long r = root(4*n-163*y*y);
        total += 2*(r+1-(r+y)%2);
    }
    return total;
}

int main() {
    std::cout << solve(10000000000000000) << '\n';
}

#include <iostream>
#include <vector>
#include <iomanip>
#include <cmath>
#include <unordered_map>

const long long MOD = 1000000000;
std::unordered_map<long long,long long> memo;
long long weight(long long n);

long long roots(long long n) {
    long long r = (long long)std::sqrt(n);
    return r*(n+1)-r*(r+1)*(2*r+1)/6;
}

long long copies(long long n) {
    long long lo = 0, hi = 1;
    while (hi < n && hi+weight(hi) <= n) {
        lo = hi;
        hi *= 2;
    }
    while (hi-lo > 1) {
        long long mid = (hi+lo)/2;
        if (mid+weight(mid) <= n) lo = mid;
        else hi = mid;
    }
    return lo;
}

long long weight(long long n) {
    if (n <= 1) return n;
    if (memo.count(n)) return memo[n];
    long long k = copies(n);
    long long value = roots(n-k)+weight(k);
    memo[n] = value;
    return value;
}

long long solve(long long n) {
    long long total = 0;
    while (n > 0) {
        long long k = copies(n);
        // Reduce modulo twice the modulus before dividing by two.
        long long circled = (n-k)%(2*MOD);
        total = (total+circled*(circled+1)/2)%MOD;
        n = k;
    }
    return total;
}

int main() {
    std::cout << std::setw(9) << std::setfill('0') << solve(1000000000000000000LL) << '\n';
}

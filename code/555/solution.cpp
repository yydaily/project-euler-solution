#include <iostream>
#include <vector>

long long squares(long long n) {
    return n*(n+1)*(2*n+1)/6;
}

long long solve(long long p, long long m) {
    long long total = 0;
    for (long long lo = 1; lo <= p/2; ) {
        // All d=k-s in this interval admit the same number of multiples.
        long long q = p/lo, hi = p/q, count = q-1;
        long long linear = (lo+hi)*(hi-lo+1)/2;
        long long quadratic = squares(hi)-squares(lo-1);
        total += count*((2*m+1)*linear-count*quadratic);
        lo = hi+1;
    }
    return total/2;
}

int main() {
    std::cout << solve(1000000, 1000000) << '\n';
}

#include <iostream>
#include <vector>

long long solve(long long n) {
    long long total = 0;
    while (n >= 4) {
        long long best = 0, start = 0;
        int top = 0;
        for (long long t = n; t > 1; t /= 2) ++top;
        for (int e = top; e >= 2 && (e+1)*n > best; --e) {
            for (long long d = 2; ; ++d) {
                long long base = 1, sum = 1;
                for (int i = 0; i < e; ++i) {
                    if (base > n/d) {
                        base = 0;
                        break;
                    }
                    base *= d;
                    sum = (d-1)*sum+base;
                }
                if (base == 0) break;
                long long scale = n/base;
                if (scale*sum > best) {
                    best = scale*sum;
                    start = scale*base;
                }
            }
        }
        // The winning progression remains optimal down to its largest term.
        if ((n-start)%2 == 0) total += n%2 == 0 ? best : -best;
        n = start-1;
    }
    return total;
}

int main() {
    std::cout << solve(100000000000000000LL) << '\n';
}

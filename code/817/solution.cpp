#include <iostream>
#include <algorithm>
#include <vector>
#include <stdexcept>

constexpr long long P = 1000000007;

long long power(long long a, long long e) {
    long long v = 1;
    while (e > 0) {
        if (e%2 == 1) v = v*a%P;
        a = a*a%P;
        e /= 2;
    }
    return v;
}

// Compute floor(m*m/P) without forming m*m.
long long quotient(long long m) {
    long long q = m/P, r = m%P;
    return q*(m+r) + r*r/P;
}

long long first(long long target) {
    long long lo = 0, hi = 16*P;
    while (lo < hi) {
        long long mid = (lo+hi)/2;
        if (quotient(mid) < target) lo = mid+1;
        else hi = mid;
    }
    return lo;
}

long long solve(int limit) {
    std::vector<char> pending(limit+1);
    long long total = 0;
    int left = 0;
    for (int d = 1; d <= limit; ++d) {
        long long r = power(P-d, (P+1)/4);
        if (r*r%P == P-d) total += std::min(r, P-r);
        else {
            pending[d] = true;
            ++left;
        }
    }
    for (int k = 1; k <= 256 && left > 0; ++k) {
        long long end = first(k*P);
        for (long long m = first(k*P-limit); m < end; ++m) {
            int d = (int)(k*P-quotient(m));
            if (pending[d]) {
                pending[d] = false;
                --left;
                total += m;
            }
        }
    }
    if (left != 0) throw std::logic_error("Search bound exhausted");
    return total;
}

int main() {
    std::cout << solve(100000) << '\n';
}

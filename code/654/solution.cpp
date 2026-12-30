#include <iostream>
#include <vector>

const int MOD = 1000000007;
using Poly = std::vector<long long>;
// Keep only coefficients of the specified parity.
Poly section(const Poly& a, const Poly& b, int odd, bool symmetric = false) {
    int n = a.size();
    Poly out(n);
    for (int i = 0; i < n; ++i) {
        int target = 2*i+odd;
        long long total = 0;
        int first = target < n ? 0 : target-n+1;
        int end = symmetric ? i : (target < n ? target+1 : n);
        for (int j = first; j < end; ++j) {
            total += a[j]*b[target-j];
            if (j%8 == 7) total %= MOD;
        }
        // Off-diagonal terms in the even coefficients of Q(z) Q(-z) occur twice.
        if (symmetric) total = 2*(total%MOD) + a[i]*b[i];
        out[i] = (total%MOD+MOD)%MOD;
    }
    return out;
}

long long solve(int n, long long m) {
    int d = n-1;
    Poly prev(n), curr(n);
    prev[0] = curr[0] = 1;
    curr[1] = MOD-1;
    if (d%2 == 0) curr[2] = MOD-1;
    for (int degree = d%2 == 1 ? 3 : 4; degree <= d; degree += 2) {
        for (int i = 0; i <= degree; ++i) {
            long long shifted = i >= 2 ? curr[i-2] : 0;
            prev[i] = (2*curr[i]-shifted-prev[i]+2*MOD)%MOD;
        }
        prev.swap(curr);
    }
    for (long long k = m+1; k > 0; k /= 2) {
        if (k < n-1) {
            n = (int)k+1;
            curr.resize(n);
            prev.resize(n);
        }
        Poly neg = curr;
        for (int i = 1; i < n; i += 2) neg[i] = -neg[i];
        prev = section(prev, neg, (int)(k%2));
        curr = section(curr, neg, 0, true);
    }
    return prev[0];
}

int main() {
    std::cout << solve(5000, 1000000000000LL) << '\n';
}

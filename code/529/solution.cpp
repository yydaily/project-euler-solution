#include <iostream>
#include <vector>

const long long MOD = 1000000007;

std::vector<long long> sequence() {
    // Encode (suffix mask, uncovered sum) as 10*mask+gap.
    const int capacity = 10240;
    std::vector<int> id(capacity, -1), state(capacity), edges(10*capacity);

    int size = 1;
    state[0] = 10;
    id[10] = 0;
    for (int i = 0; i < size; ++i) {
        int mask = state[i]/10, gap = state[i]%10;
        for (int d = 0; d < 10 && gap+d <= 10; ++d) {
            int moved = mask << d;
            int key = 10*((moved&1023)|1) + ((moved&1024) != 0 ? 0 : gap+d);
            if (id[key] < 0) {
                id[key] = size;
                state[size++] = key;
            }
            edges[10*i+d] = id[key];
        }
    }

    std::vector<long long> dp(size), values(2*size);
    dp[0] = 1;
    for (int t = 0; t < 2*size; ++t) {
        std::vector<long long> next(size);
        for (int i = 0; i < size; ++i) {
            long long v = dp[i]%MOD;
            int gap = state[i]%10;
            if (gap == 0) values[t] += v;
            for (int d = 0; d < 10 && gap+d <= 10; ++d)
                next[edges[10*i+d]] += v;
        }
        values[t] %= MOD;
        dp.swap(next);
    }
    return values;
}

long long inverse(long long a) {
    long long result = 1;
    for (long long e = MOD-2; e > 0; e >>= 1) {
        if ((e&1) != 0) result = result*a%MOD;
        a = a*a%MOD;
    }
    return result;
}

// Berlekamp-Massey. c[0] stays equal to one.
std::vector<long long> recurrence(const std::vector<long long>& v) {
    int n = v.size();
    std::vector<long long> c(n+1), old(1);
    c[0] = old[0] = 1;
    int degree = 0, oldDegree = 0, shift = 1;
    long long last = 1;
    for (int i = 0; i < n; ++i) {
        long long delta = v[i];
        for (int j = 1; j <= degree; ++j) delta = (delta+c[j]*v[i-j])%MOD;
        if (delta != 0) {
            long long factor = delta*inverse(last)%MOD;
            std::vector<long long> saved;
            if (2*degree <= i) saved.assign(c.begin(), c.begin()+degree+1);
            for (int j = shift; j <= shift+oldDegree && j <= n; ++j)
                c[j] = (c[j]+MOD-factor*old[j-shift]%MOD)%MOD;
            if (2*degree <= i) {
                oldDegree = degree;
                degree = i+1-degree;
                old.swap(saved);
                last = delta;
                shift = 0;
            }
        }
        ++shift;
    }
    std::vector<long long> coeff(degree);
    for (int i = 0; i < degree; i++) coeff[i] = (MOD-c[i+1])%MOD;
    return coeff;
}

long long solve(long long n) {
    auto v = sequence(), coeff = recurrence(v);
    int k = coeff.size();
    std::vector<long long> a(2*k);
    a[0] = 1;
    long long bit = 1;
    while (bit <= n/2) bit *= 2;
    // Square and optionally multiply by x, then reduce high powers.
    for (; bit > 0; bit >>= 1) {
        std::vector<long long> b(2*k);
        int shift = (n&bit) != 0 ? 1 : 0;
        for (int i = 0; i < k; i++) {
            if (a[i] == 0) continue;
            // Each off-diagonal product appears twice in a square.
            int diag = 2*i+shift;
            b[diag] = (b[diag]+a[i]*a[i])%MOD;
            for (int j = i+1; j < k; j++) {
                int pos = i+j+shift;
                b[pos] = (b[pos]+2*a[i]*a[j])%MOD;
            }
        }
        for (int i = 2*k-1; i >= k; --i) {
            if (b[i] == 0) continue;
            for (int j = 0; j < k; j++)
                b[i-1-j] = (b[i-1-j]+b[i]*coeff[j])%MOD;
        }
        a = b;
    }
    long long total = MOD-1; // exclude zero
    for (int i = 0; i < k; ++i) total = (total+a[i]*v[i])%MOD;
    return total;
}

int main() {
    std::cout << solve(1000000000000000000LL) << '\n';
}

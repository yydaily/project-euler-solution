#include <iostream>
#include <vector>

long long gcd(long long a, long long b) {
    while (b != 0) {
        long long r = a%b;
        a = b;
        b = r;
    }
    return a;
}


long long solve(int n) {
    if (n < 2) return 0;
    // Index i represents 2*i+1.
    std::vector<char> composite(n/2);
    composite[0] = true;
    for (int d = 3; d*d < n; d += 2)
        if (!composite[d/2])
            for (int i = d*d/2; i < n/2; i += d) composite[i] = true;

    long long total = 0;
    // The only odd k uses u = 1 and even v.
    for (int v = 2; 3*v*v <= n; v += 2) {
        int b = 3*v-1, c = 3*v*v-1;
        if (!composite[b/2] && !composite[c/2]) total += 2+b+c;
    }
    std::vector<int> candidates;
    for (int k = 2; k <= n/4; k += 2) {
        candidates.clear();
        for (int v = 1; k*v*v <= n; ++v) {
            int c = k*v*v-1;
            if (composite[c/2]) continue;
            // Earlier candidates already have a prime first term.
            for (int u : candidates) {
                int b = k*u*v-1;
                if (!composite[b/2] && gcd(u,v) == 1) total += k*u*u-1+b+c;
            }
            candidates.push_back(v);
        }
    }
    return total;
}

int main() {
    std::cout << solve(100000000) << '\n';
}

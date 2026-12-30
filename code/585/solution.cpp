#include <iostream>
#include <vector>
#include <cmath>

long long gcd(long long a, long long b) {
    while (b != 0) {
        long long r = a%b;
        a = b;
        b = r;
    }
    return a;
}


long long solve(int n) {
    int root = (int)std::sqrt(n), limit = n/3;
    std::vector<long long> counts(limit+1);
    for (int i = 1; i <= limit; ++i) counts[i] = i;
    for (int p = 2; p <= limit; ++p)
        if (counts[p] == p)
            for (int i = p; i <= limit; i += p) counts[i] -= counts[i]/p;
    for (int i = 1; i <= limit; ++i) counts[i] /= 2;

    // Remove ratios of coprime squares in both counts.
    long long single = (long long)(n-1)*(n-1)/4;
    for (int a = 2; a <= root; ++a) {
        for (int b = 1; b < a && a*a+b*b <= n; ++b) {
            if (gcd(a, b) != 1) continue;
            int s = a*a+b*b;
            single -= n/s;
            if (s <= limit) --counts[s];
        }
    }
    // Prefix sums let us combine all t with the same floor(n/(s*t)).
    for (int i = 1; i <= limit; ++i) counts[i] += counts[i-1];
    long long twice = 0;
    for (int s = 3; s <= root; ++s) {
        long long c = counts[s]-counts[s-1];
        int bound = n/s;
        twice += c*c*(bound/s);
        for (int t = s+1; t <= bound; ) {
            int q = bound/t, end = bound/q;
            twice += 2*c*(counts[end]-counts[t-1])*q;
            t = end+1;
        }
    }
    std::vector<long long>().swap(counts);

    // Store small ratios in order of increasing sum within each kernel.
    std::vector<int> kernel(root+1);
    for (int i = 1; i <= root; ++i) kernel[i] = i;
    for (int d = 1; d <= root; ++d)
        for (int m = 2; d*m*m <= root; ++m) kernel[d*m*m] = kernel[d];
    int size = n/4+1, index = 0;
    std::vector<int> head(size), link(size), value(size);
    for (int s = root; s >= 3; --s) {
        for (int a = 1; 2*a < s; ++a) {
            int b = s-a, r = kernel[a]*kernel[b];
            if (r == 1 || gcd(a, b) != 1) continue;
            value[++index] = s;
            link[index] = head[r];
            head[r] = index;
        }
    }

    // Subtract ratios with matching squarefree parts.
    for (int d = 1; d <= root/2; ++d) {
        for (int e = d+1; d*e < size; ++e) {
            int first = head[d*e];
            if (first == 0) continue;
            int bound = n/value[first];
            for (int v = 1; e*v*v+d <= bound; ++v) {
                if (gcd(d, v) != 1) continue;
                int b = e*v*v;
                for (int u = 1; d*u*u+b <= bound; ++u) {
                    int a = d*u*u;
                    if (gcd(u, e*v) != 1) continue;
                    int t = a+b, cap = n/t;
                    for (int j = first; j != 0; j = link[j]) {
                        int s = value[j];
                        if (s > t || s > cap) break;
                        twice -= (s == t ? 1 : 2)*(cap/s);
                    }
                }
            }
        }
    }
    return single + twice/2;
}

int main() {
    std::cout << solve(5000000) << '\n';
}

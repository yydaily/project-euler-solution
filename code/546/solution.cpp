#include <iostream>
#include <vector>

const long long MOD = 1000000007;

long long count(int k, long long n) {
    std::vector<long long> poly{1};
    for (int degree = 0; n > 0; degree++, n /= k) {
        int digit = (int)(n%k);
        // Multiply by a power of the length-k geometric sum.
        for (int pass = 0; pass < degree+2; pass++) {
            int len = poly.size();
            std::vector<long long> out(len+k-1);
            long long window = 0;
            for (int i = 0; i < len+k-1; i++) {
                if (i < len) window += poly[i];
                if (i >= k) window -= poly[i-k];
                out[i] = window%MOD;
            }
            poly = out;
        }
        int len = ((int)poly.size()+k-1-digit)/k;
        std::vector<long long> next(len);
        for (int i = 0; i < len; i++) next[i] = poly[i*k+digit];
        poly = next;
    }
    return poly[0];
}

long long solve() {
    long long total = 0;
    for (int k = 2; k <= 10; k++) total += count(k, 100000000000000LL);
    return total%MOD;
}

int main() {
    std::cout << solve() << '\n';
}

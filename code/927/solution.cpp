#include <iostream>
#include <vector>
#include <stdexcept>
bool hits(long long q, int p) {
    long long x = 1, anchor = 1;
    for (int span = 1; ; span *= 2) {
        for (int i = 0; i < span; ++i) {
            if (p == 2) {
                x = (x*x + 1) % q;
            } else {
                long long y = 1, base = x;
                for (int e = p; e > 0; e /= 2) {
                    if (e % 2 == 1) y = y*base % q;
                    base = base*base % q;
                }
                x = (y + 1) % q;
            }
            if (x == 0) return true;
            if (x == anchor) return false;
        }
        anchor = x;
    }
}

long long solve(int limit) {
    std::vector<bool> composite(limit/2+1);
    std::vector<int> primes;
    std::vector<int> products = {1};
    for (int q = 2; q <= limit; ++q) {
        if (q > 2 && (q%2 == 0 || composite[q/2])) continue;
        if (q > 2 && q <= limit/q) {
            primes.push_back(q);
            for (int i = q*q; i <= limit; i += 2*q) composite[i/2] = true;
        }
        if (q > 2 && (q%4 != 1 || !hits(q, 2))) continue;
        int n = q-1;
        while (n%2 == 0) n /= 2;
        for (int p : primes) {
            if (p*p > n) break;
            if (n%p != 0) continue;
            if (!hits(q, p)) {
                n = 0;
                break;
            }
            while (n%p == 0) n /= p;
        }
        if (n == 0 || (n > 1 && !hits(q, n))) continue;
        if (q <= limit/q && hits(q*q, 2)) throw std::logic_error("square needs testing");
        int size = products.size();
        for (int i = 0; i < size; ++i) {
            int x = products[i];
            if (x <= limit/q) products.push_back(x*q);
        }
    }
    long long total = 0;
    for (int x : products) total += x;
    return total;
}

int main() {
    std::cout << solve(10000000) << '\n';
}

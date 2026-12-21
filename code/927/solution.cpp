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
    std::vector<int> factor(limit+1);
    std::vector<int> products = {1};
    for (int q = 2; q <= limit; ++q) {
        if (factor[q] != 0) continue;
        if (q <= limit/q) {
            for (int i = q*q; i <= limit; i += q)
                if (factor[i] == 0) factor[i] = q;
        }
        if (q > 2 && (q%4 != 1 || !hits(q, 2))) continue;
        int n = q-1;
        while (n%2 == 0) n /= 2;
        while (n > 1) {
            int p = factor[n] == 0 ? n : factor[n];
            if (!hits(q, p)) break;
            while (n%p == 0) n /= p;
        }
        if (n != 1) continue;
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

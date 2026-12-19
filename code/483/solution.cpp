#include <iostream>
#include <vector>
#include <unordered_map>
#include <iomanip>
#include <sstream>

long long gcd(long long a, long long b) {
    while (b != 0) {
        long long t = a%b;
        a = b;
        b = t;
    }
    return a;
}

double solve(int n) {
    std::vector<int> largest(n+1);
    for (int p = 2; p <= n; p++)
        if (largest[p] == 0)
            for (int j = p; j <= n; j += p) largest[j] = p;

    using Row = std::unordered_map<long long, double>;
    std::vector<Row> dp(n+1);
    dp[0][1] = 1;
    for (int p = n; p >= 2; p--) {
        if (largest[p] != p) continue;
        for (int len = n/p*p; len >= p; len -= p) {
            if (largest[len] != p) continue;
            // Add all positive multiplicities of this cycle length.
            for (int used = n-len; used >= 0; used--) {
                for (auto [order, weight] : dp[used]) {
                    double w = weight;
                    long long next = order/gcd(order,len)*len;
                    for (int i = used+len; i <= n; i += len) {
                        w /= i-used;
                        dp[i][next] += w;
                    }
                }
            }
        }
        // No subsequent length is divisible by p.
        for (int i = 0; i <= n; i++) {
            Row reduced;
            for (auto [key, w] : dp[i]) {
                long long order = key;
                while (order%p == 0) {
                    order /= p;
                    w *= p*p;
                }
                reduced[order] += w;
            }
            dp[i].swap(reduced);
        }
    }
    double value = 0;
    for (int i = 0; i <= n; i++)
        value = value/(n-i+1)+dp[i][1];
    return value;
}

int main() {
    std::ostringstream out;
    out << std::scientific << std::setprecision(9) << solve(350);
    auto s = out.str();
    s.erase(s.find('+'), 1);
    std::cout << s << '\n';
}

#include <iostream>
#include <cstdlib>
#include <set>
int phi(int n) {
    int v = n;
    for (int p = 2; p*p <= n; ++p) {
        if (n % p != 0) continue;
        v -= v / p;
        while (n % p == 0) n /= p;
    }
    if (n > 1) v -= v / n;
    return v;
}

int solve() {
    int speeds[] = {0, 11, 719};
    std::set<int> denominators;
    for (int a : speeds) {
        for (int b : speeds) {
            if (a == b) continue;
            int x = b-a, y = 730-2*a-b;
            int det = std::abs(719*x - 11*y);
            for (int d = 1; d*d <= det; ++d) {
                if (det % d != 0) continue;
                for (int q : {d, det/d})
                    if ((x-11) % q != 0 || (y-719) % q != 0)
                        denominators.insert(q);
            }
        }
    }
    int total = 0;
    for (int q : denominators) total += phi(q);
    return total;
}

int main() {
    std::cout << solve() << '\n';
}

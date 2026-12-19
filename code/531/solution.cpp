#include <iostream>
#include <vector>
using namespace std;

int main() {
    int limit = 1005000;
    vector<int> phi(limit);
    for (int i = 0; i < limit; i++) {
        phi[i] = i;
    }
    for (int p = 2; p < limit; p++) {
        if (phi[p] == p) {
            for (int j = p; j < limit; j += p) {
                phi[j] -= phi[j] / p;
            }
        }
    }
    long long total = 0LL;
    for (int n = 1000000; n < limit; n++) {
        for (int m = n + 1; m < limit; m++) {
            int a = n;
            int b = m;
            long long x = 1LL;
            long long y = 0LL;
            while (b != 0) {
                int q = a / b;
                int remainder = a % b;
                a = b;
                b = remainder;
                long long next = x - static_cast<long long>(q) * y;
                x = y;
                y = next;
            }
            int difference = phi[m] - phi[n];
            if (difference % a == 0) {
                long long period = static_cast<long long>(m / a);
                long long k =
                    ((static_cast<long long>(difference / a) * x) % period + period) % period;
                total += static_cast<long long>(phi[n]) + static_cast<long long>(n) * k;
            }
        }
    }
    cout << total << "\n";
}

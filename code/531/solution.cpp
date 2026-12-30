#include <iostream>
#include <vector>
using namespace std;

int main() {
    const int start = 1000000, limit = 1005000;
    vector<int> phi(limit-start), rest(limit-start);
    for (int i = 0; i < limit-start; i++) phi[i] = rest[i] = start+i;
    for (int p = 2; p*p < limit; p++) {
        for (int i = (p-start%p)%p; i < limit-start; i += p) {
            if (rest[i]%p != 0) continue;
            phi[i] -= phi[i]/p;
            do { rest[i] /= p; } while (rest[i]%p == 0);
        }
    }
    // At most one prime above the square root can remain.
    for (int i = 0; i < limit-start; i++)
        if (rest[i] > 1) phi[i] -= phi[i]/rest[i];
    long long total = 0LL;
    for (int n = start; n < limit; n++) {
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
            int difference = phi[m-start] - phi[n-start];
            if (difference % a == 0) {
                long long period = static_cast<long long>(m / a);
                long long k =
                    ((static_cast<long long>(difference / a) * x) % period + period) % period;
                total += static_cast<long long>(phi[n-start]) + static_cast<long long>(n) * k;
            }
        }
    }
    cout << total << "\n";
}

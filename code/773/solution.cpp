#include <iostream>
#include <vector>
#include <iomanip>

bool prime(int p) {
    for (int d = 3; d*d <= p; d += 2)
        if (p % d == 0) return false;
    return true;
}

long long solve(int k) {
    const long long mod = 1000000007;
    long long product = 1, phi = 1;
    long long w[] = {1,0,0,0};
    for (int p = 7; k > 0; p += 10) {
        if (!prime(p)) continue;
        --k;
        product = product*p % mod;
        phi = phi*(p-1) % mod;
        long long last = w[3];
        for (int i = 3; i > 0; --i) w[i] = (w[i]-w[i-1]+mod)%mod;
        w[0] = (w[0]-last+mod)%mod;
    }
    long long correction = 2*w[0]-4*w[1]-2*w[2]+4*w[3];
    return product*((5*phi+correction+6*mod)%mod)%mod;
}

int main() {
    std::cout << solve(97) << '\n';
}

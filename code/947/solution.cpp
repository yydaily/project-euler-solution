#include <iostream>
#include <vector>
#include <algorithm>
const long long mod = 999999893;
struct Event {
    long long period, count;
};

std::vector<std::vector<Event>> events;
std::vector<int> power;

long long gcd(long long x, long long y) {
    while (y != 0) {
        long long r = x%y;
        x = y;
        y = r;
    }
    return x < 0 ? -x : x;
}

long long fixed(int d, int q) {
    long long x = 0, y = 1;
    int bit = 1;
    while (2*bit <= d) bit *= 2;
    for (; bit > 0; bit /= 2) {
        long long a = x*(2*y-x+q)%q, b = (x*x+y*y)%q;
        if ((d & bit) != 0) {
            x = b;
            y = (a+b)%q;
        } else {
            x = a;
            y = b;
        }
    }
    long long g = gcd(x, y-1);
    if (g == 0) return 1LL*q*q;
    long long det = (y-x-1)*(y-1)-x*x;
    return gcd(g,q)*gcd(det/g,q);
}

void prepare(int q, int p) {
    int base = p == 2 ? 3 : p == 5 ? 20 : (p%5 == 1 || p%5 == 4 ? p-1 : 2*(p+1));
    int bound = base*(q/p);
    std::vector<int> ds;
    for (int i = 1; i <= bound/i; ++i) {
        if (bound%i != 0) continue;
        ds.push_back(i);
        if (i*i != bound) ds.push_back(bound/i);
    }
    std::sort(ds.begin(), ds.end());
    for (int d : ds) {
        long long count = fixed(d, q);
        for (Event e : events[q])
            if (d%e.period == 0) count -= e.count;
        if (count != 0) events[q].push_back({d, count});
    }
}

long long combine(int m, long long period) {
    if (m == 1) return period*period % mod;
    int q = power[m];
    long long total = 0;
    for (Event e : events[q]) {
        long long next = period/gcd(period,e.period)*e.period;
        total = (total + e.count%mod * combine(m/q, next)) % mod;
    }
    return total;
}

long long solve(int n) {
    power.assign(n+1, 0);
    events.assign(n+1, {});
    for (int p = 2; p <= n; ++p) {
        if (power[p] != 0) continue;
        for (int q = p; ; q *= p) {
            for (int i = q; i <= n; i += q) power[i] = q;
            prepare(q, p);
            if (q > n/p) break;
        }
    }
    long long total = 0;
    for (int m = 1; m <= n; ++m) total += combine(m, 1);
    return total % mod;
}

int main() {
    std::cout << solve(1000000) << '\n';
}

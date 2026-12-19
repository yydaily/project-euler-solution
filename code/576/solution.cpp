#include <iostream>
#include <vector>
#include <iomanip>
#include <algorithm>
#include <stdexcept>
#include <cstdlib>

const long long BASE = 1000000000000L;
const long long SCALE = 1000000000000000000L;

struct Event { long long position, change; };

long long point(long long hi, long long lo, long long k) {
    long long q = k*lo / BASE, r = k*lo % BASE;
    return (k*hi + q) % BASE * 1000000 + r/1000000;
}

double solve(int n, long long gap) {
    std::vector<Event> events;
    long long total = 0;
    for (int p = 2; p <= n; ++p) {
        int d = 2;
        while (d*d <= p && p%d != 0) ++d;
        if (d*d <= p) continue;
        // Extract 24 decimal places keeping only the square root remainder.
        __int128 u = 0, rem = 1;
        for (int i = 0; i < 24; ++i) {
            rem *= 100;
            int digit = 9;
            while (p*digit*(20*u + digit) > rem) --digit;
            rem -= p*digit*(20*u + digit);
            u = 10*u + digit;
        }
        long long hi = u/BASE, lo = u%BASE;
        int a = 0, b = 0;
        for (int j = 1; a == 0 || b == 0; ++j) {
            long long x = point(hi, lo, j);
            if (x <= 2 || SCALE-x <= 2 || std::abs(x-gap) <= 2 ||
                std::abs(x-SCALE+gap) <= 2)
                throw std::runtime_error("precision");
            if (a == 0 && x < gap) a = j;
            if (b == 0 && x > SCALE-gap) b = j;
        }
        if (a+b >= 1000000) throw std::runtime_error("range");
        total += a*hi;
        int k = a;
        long long previous = 0;
        while (k != b) {
            long long position, change;
            if (k > b) {
                k -= b;
                position = point(hi, lo, k) - gap;
                change = -b*hi;
            } else {
                position = point(hi, lo, k);
                k += a;
                change = a*hi;
            }
            if (position <= previous+2 || position >= SCALE-gap-2)
                throw std::runtime_error("order");
            previous = position;
            events.push_back({position, change});
        }
    }

    std::sort(events.begin(), events.end(), [](Event a, Event b) { return a.position < b.position; });
    long long best = total, last = 0;
    for (Event event : events) {
        if (event.position - last <= 2)
            throw std::runtime_error("precision");
        last = event.position;
        total += event.change;
        if (total > best) best = total;
    }
    return best/(double)BASE;
}

int main() {
    std::cout << std::fixed << std::setprecision(4) << solve(100, SCALE/50000) << '\n';
}

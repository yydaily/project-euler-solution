#include <iostream>
#include <vector>
#include <iomanip>
#include <queue>
#include <stdexcept>
#include <cstdlib>

const long long BASE = 1000000000000L;
const long long SCALE = 1000000000000000000L;

long long point(long long hi, long long lo, long long k) {
    long long q = k*lo / BASE, r = k*lo % BASE;
    return (k*hi + q) % BASE * 1000000 + r/1000000;
}

struct Stream {
    long long hi, lo, a, b, k, position = 0, change = 0;

    bool advance(long long gap) {
        if (k == b) return false;
        long long previous = position;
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
        return true;
    }

    bool operator<(const Stream& other) const { return position > other.position; }
};

double solve(int n, long long gap) {
    std::priority_queue<Stream> events;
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
        Stream stream{hi, lo, a, b, a};
        if (stream.advance(gap)) events.push(stream);
    }

    long long best = total, last = 0;
    while (!events.empty()) {
        Stream event = events.top();
        events.pop();
        if (event.position - last <= 2)
            throw std::runtime_error("precision");
        last = event.position;
        total += event.change;
        if (total > best) best = total;
        if (event.advance(gap)) events.push(event);
    }
    return best/(double)BASE;
}

int main() {
    std::cout << std::fixed << std::setprecision(4) << solve(100, SCALE/50000) << '\n';
}

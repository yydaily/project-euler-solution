#include <iostream>
#include <vector>

using namespace std;
using i64 = long long;

int gcd(int x, int y) {
    while (y != 0) {
        int r = x % y;
        x = y;
        y = r;
    }
    return x;
}

void divisors(int n, const vector<unsigned short>& factor, vector<int>& values) {
    values.clear();
    values.push_back(1);
    while (n > 1) {
        int p = n % 2 ? factor[n / 2] : 2;
        if (!p) p = n;
        int size = values.size();
        while (n % p == 0) {
            n /= p;
            int end = values.size();
            for (int j = end - size; j < end; ++j)
                values.push_back(values[j] * p);
        }
    }
}

i64 solve(int limit) {
    int bound = 4 * limit * limit;
    // Only odd composites need a stored factor, at most sqrt(bound).
    vector<unsigned short> factor(bound / 2 + 1);
    for (int p = 3; p * p <= bound; p += 2)
        if (!factor[p / 2])
            for (int i = p * p; i <= bound; i += 2 * p)
                factor[i / 2] = p;

    vector<int> head(2 * limit, -1);
    vector<int> first, second;
    i64 total = 0;
    for (int r = 2; r <= limit; r += 2) {
        int square = r * r;
        divisors(square, factor, first);
        int size = first.size();
        vector<int> next(size);
        for (int x = 1; x * x <= 3 * square; ++x) {
            int g = gcd(x, r), u = x / g, v = r / g;
            int t = u * u + v * v;
            for (int i = 0; i < size; ++i) {
                int key = first[i] % u;
                next[i] = head[key];
                head[key] = i;
            }
            divisors(t, factor, second);
            for (int b : second) {
                int c = t / b;
                // a must be congruent to -g*c modulo u.
                int key = (u - g * c % u) % u;
                for (int i = head[key]; i >= 0; i = next[i]) {
                    int a = first[i], h = square / a;
                    i64 d = (i64) a * b, e = (i64) h * c;
                    if (d <= e && d >= u * x - r * v && (e + r * v) % u == 0 && gcd(b, h) == 1)
                        total += 2 * (x + (d + e + 2 * r * v) / u);
                }
            }
            for (int a : first)
                head[a % u] = -1;
        }
    }
    return total;
}

int main() {
    cout << solve(2000) << '\n';
}

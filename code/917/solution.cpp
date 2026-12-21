#include <iostream>
#include <vector>
struct Hull {
    std::vector<long long> x, y;

    void add(long long i, long long v) {
        int k = int(x.size()) - 1;
        while (k > 0 && (y[k] - y[k-1]) * (i - x[k]) >=
                        (v - y[k]) * (x[k] - x[k-1])) {
            x.pop_back();
            y.pop_back();
            --k;
        }
        x.push_back(i);
        y.push_back(v);
    }

    long long dx(int i) const { return x[i+1] - x[i]; }
    long long dy(int i) const { return y[i+1] - y[i]; }
    int last() const { return int(x.size()) - 1; }
};

long long solve(int n) {
    Hull a, b;
    long long s = 102022661, total = 0;
    for (int k = 0; k < n; ++k) {
        long long t = s * s % 998388889;
        a.add(k, s);
        b.add(k, t);
        total += s + t;
        s = t * t % 998388889;
    }

    // Take the edge with smaller slope, charging the other coordinate.
    int i = 0, j = 0;
    while (i < a.last() || j < b.last()) {
        if (j == b.last() || (i < a.last() && a.dy(i) * b.dx(j) <= b.dy(j) * a.dx(i))) {
            total += a.dx(i) * b.y[j];
            ++i;
        } else {
            total += b.dx(j) * a.y[i];
            ++j;
        }
    }
    return total;
}

int main() {
    std::cout << solve(10000000) << '\n';
}

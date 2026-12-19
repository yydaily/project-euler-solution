#include <iostream>
#include <vector>
#include <algorithm>

long long gcd(long long a, long long b) {
    while (b != 0) {
        long long r = a%b;
        a = b;
        b = r;
    }
    return a;
}


long long solve(int n) {
    std::vector<int> x(n), y(n);
    long long state = 290797;
    for (int i = 0; i < n; ++i) {
        state = state*state % 50515093;
        x[i] = (int)(state%2000)-1000;
        state = state*state % 50515093;
        y[i] = (int)(state%2000)-1000;
    }
    std::vector<long long> keys(n*(n-1)/2);
    int size = 0;
    for (int i = 0; i < n; ++i) {
        for (int j = 0; j < i; ++j) {
            long long dx = x[i]-x[j], dy = y[i]-y[j];
            long long g = gcd(dx < 0 ? -dx : dx, dy < 0 ? -dy : dy);
            if (g == 0) continue;
            if (dx < 0 || (dx == 0 && dy < 0)) g = -g;
            dx /= g;
            dy /= g;
            long long direction = dx*4096+dy+2048;
            keys[size++] = (direction << 23) + dx*y[i]-dy*x[i] + (1 << 22);
        }
    }
    std::sort(keys.begin(), keys.begin()+size);
    long long lines = 0, parallel = 0, group = 0, previous = -1;
    for (int i = 0; i < size; ++i) {
        long long key = keys[i];
        if (key == previous) continue;
        if (previous < 0 || (key >> 23) != (previous >> 23)) {
            parallel += group*group;
            group = 0;
        }
        previous = key;
        ++group;
        ++lines;
    }
    return lines*lines-parallel-group*group;
}

int main() {
    std::cout << solve(2500) << '\n';
}

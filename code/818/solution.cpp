#include <iostream>
#include <bitset>
#include <vector>

using Line = std::bitset<81>;

Line line(int a, int b, int c) {
    Line bits;
    bits.set(a).set(b).set(c);
    return bits;
}

int third(int a, int b) {
    int c = 0;
    for (int s = 1; s <= 27; s *= 3) c += (3-(a/s+b/s)%3)%3*s;
    return c;
}

long long choose(int n, int k) {
    long long result = 1;
    for (int i = 1; i <= k; ++i) result = result*(n-i+1)/i;
    return result;
}

long long solve(int n) {
    std::vector<Line> lines;
    for (int a = 0; a < 81; ++a) {
        for (int b = a+1; b < 81; ++b) {
            int c = third(a,b);
            if (c > b) lines.push_back(line(a,b,c));
        }
    }

    // Equal, intersecting, parallel, skew.
    Line second[] = {line(0,1,2), line(0,3,6), line(3,4,5), line(9,12,15)};
    int weights[] = {1, 117, 26, 936};
    long long freq[13] = {};
    for (int t = 0; t < 4; ++t) {
        Line prefix = second[0] | second[t];
        for (Line next : lines) {
            Line used = prefix | next;
            for (Line last : lines) freq[(used | last).count()] += weights[t];
        }
    }
    long long ans = 0;
    for (int k = 3; k <= 12 && k <= n; ++k) ans += freq[k]*choose(81-k,n-k);
    return ans*1080;
}

int main() {
    std::cout << solve(12) << '\n';
}

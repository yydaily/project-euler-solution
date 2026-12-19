#include <algorithm>
#include <cmath>
#include <cstdlib>
#include <iostream>
#include <limits>

using Wide = __int128;
using Int = long long;
constexpr Wide SCALE = Wide(1000000000000LL)*1000000000;
constexpr Wide PI = Wide(3141592653589LL)*1000000000 + 793238462;

Int closest(Int d, Int limit) {
    Int root = std::sqrt(d), a = root, m = 0, den = 1;
    Int p = 1, q = 0, u = 0, v = 1;
    while (q <= 2*limit) {
        Int next = a*p+u;
        u = p;
        p = next;
        next = a*q+v;
        v = q;
        q = next;
        m = den*a-m;
        den = (d-m*m)/den;
        a = (root+m)/den;
    }
    Int inverse = v*(Wide(p)*v-Wide(q)*u);
    Int center = PI*q/SCALE;
    double fraction = double(PI*q%SCALE)/double(SCALE);
    double delta = double(Wide(d)*q*q-Wide(p)*p)/(q*std::sqrt(d)+p);

    double best = std::numeric_limits<double>::infinity();
    Int answer = 0;
    for (Int r = 0; r <= best+2; ++r) {
        for (Int t : {center-r, center+r+1}) {
            Int b = Wide(t)*inverse%q;
            if (b < 0) b += q;
            if (2*b > q) b -= q;
            a = (t-Wide(p)*b)/q;
            if (std::abs(b) > limit || std::abs(a) > limit) continue;
            double error = std::abs(t-center - fraction + b*delta);
            if (error < best) {
                best = error;
                answer = std::abs(a);
            }
        }
    }
    return answer;
}

int main() {
    Int total = 0;
    for (int d = 2; d < 100; ++d) {
        int root = std::sqrt(d);
        if (root*root != d) total += closest(d, 10000000000000LL);
    }
    std::cout << total << '\n';
}

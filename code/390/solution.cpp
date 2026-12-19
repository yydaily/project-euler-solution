#include <iostream>
using namespace std;
using i64 = long long;

i64 visit(i64 b, i64 c, i64 delta, i64 bound) {
    // Twice the area equals b*c + delta. Children have a larger maximum.
    i64 twice = b*c + delta;
    i64 total = twice/2;
    auto extend = [&](i64 x, i64 y, i64 q) {
        // z >= x*q, so this test bounds both products before multiplication.
        if (x > bound/x/q) return;
        i64 z = 2*x*q + y;
        if (z <= (bound-q)/x) total += visit(x, z, q, bound);
    };
    i64 plus = twice + b*c;
    extend(b, c, plus);
    extend(c, b, plus);
    extend(c, -b, delta);
    return total;
}

i64 solve(i64 limit) {
    i64 answer = 0;
    for (i64 b = 2; b*(2*b*b+1) <= 2*limit; b += 2)
        answer += visit(b, 2*b*b, b, 2*limit);
    return answer;
}

int main() {
    cout << solve(10000000000LL) << '\n';
}

#include <iostream>

using namespace std;
using i64 = long long;

i64 squares(i64 n) {
    // Polynomial differences also work across negative indices.
    return n * (n + 1) * (2 * n + 1) / 6;
}

i64 solve(int length) {
    int seed = 123456;
    i64 mass = 0, moment = 0, initial = 0;
    for (int i = 1; i <= length; ++i) {
        seed = (seed >> 1) ^ ((seed & 1) == 1 ? 926252 : 0);
        i64 beans = (seed & 2047) + 1;
        mass += beans;
        moment += i * beans;
        initial += i * i * beans;
    }
    // A consecutive interval of mass+1 bowls, with one missing bean.
    i64 offset = moment - mass * (mass - 1) / 2;
    i64 rem = (offset % mass + mass) % mass;
    i64 left = (offset - rem) / mass;
    i64 right = left + mass, gap = right - rem;
    i64 after = squares(right) - squares(left - 1) - gap * gap;
    return (after - initial) / 2;
}

int main() {
    cout << solve(1500) << '\n';
}

#include <iostream>
#include <cmath>
using Int = long long;

Int perimeter(double degrees, Int limit) {
    double angle = degrees * acos(-1.0) / 180;
    double root = tan(asin(4*tan(angle)/3)/4);
    double error = 1, area = 0;
    Int result = 0;
    for (double target : {root, (1-root)/(1+root)}) {
        Int a = 0, b = 1, c = 1, d = 1;
        while (true) {
            Int p = a+c, q = b+d;
            if (p*p+q*q > limit) break;
            if (p < target*q) {
                a = p;
                b = q;
            } else {
                c = p;
                d = q;
            }
        }
        for (int k = 0; k < 2; ++k) {
            Int p = k == 0 ? a : c, q = k == 0 ? b : d;
            if (p == 0 || p == q) continue;
            Int u = q*q-p*p, v = 2*p*q, w = q*q+p*p;
            if (w % 2 == 0) {
                u /= 2;
                v /= 2;
                w /= 2;
            }
            Int scale = limit / w;
            double delta = fabs(atan(1.5*(u/(double)w)*(v/(double)w)) - angle);
            double size = (double)u*v*scale*scale;
            if (delta < error || (delta == error && size > area)) {
                error = delta;
                area = size;
                result = (u+v+w)*scale;
            }
        }
    }
    return result;
}

Int solve() {
    Int sum = 0;
    for (int i = 1; i <= 45000; ++i)
        sum += perimeter(cbrt(i), 10000000000LL);
    return sum;
}

int main() {
    std::cout << solve() << '\n';
}

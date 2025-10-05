 #version 330 core
# define M_PI		3.14159265358979323846	/* pi */
# define M_PI_2		1.57079632679489661923	/* pi/2 */

in vec4 position;
// in vec2 texCoord;

// uniform vec2 u_mid;
uniform float u_radius;
uniform float u_time;
uniform vec2 u_window;

out vec3 v_color;

void main() {
    // float angle = texCoord.x;
    // float which = texCoord.y;
    float angle = position.x;
    float is_pt2 = position.y;

    // factor evolves with time (like your factor += FACTOR_UPDATE)
    // float factor = 1.0 + u_time * 0.03;
    float factor = 2.0 + u_time;

    angle = (is_pt2 < 0.5) ? angle : (angle * factor);
    vec2 pos = u_radius * vec2(cos(angle), sin(angle));

    // normalized device coords
    vec2 ndc = (pos / u_window);
    ndc.y = -ndc.y;
    gl_Position = vec4(ndc, 0.0, 1.0);

    // color from sine waves, phase shifted
    float r = (sin(factor) + 1.0);
    float g = (sin(factor + M_PI) + 1.0);
    float b = (sin(factor + M_PI_2) + 1.0);
    v_color = vec3(r, g, b);
}
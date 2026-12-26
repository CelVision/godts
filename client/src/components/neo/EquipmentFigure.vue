<template>
  <svg viewBox="0 0 144 308" fill="none" aria-hidden="true">
    <defs>
      <linearGradient id="metal" x1="0" x2="1">
        <stop stop-color="#345250"/><stop offset=".5" stop-color="#597873"/><stop offset="1" stop-color="#3a5a56"/>
      </linearGradient>
      <pattern id="raster" patternUnits="userSpaceOnUse" width="3" height="3">
        <path d="M0 1H3" stroke="#071c22" stroke-opacity=".3"/>
      </pattern>
      <g id="half" stroke-linecap="round" stroke-linejoin="round">
        <!-- Outer contour, wrist guard, elbow and shoulder plates -->
        <path d="M72 151H50L48 145L49 127L43 112L42 91L38 100L35 116L33 126L24 151L23 160L21 168L14 174L10 170L10 157L14 146L15 123L19 107L22 91L23 75L28 61L36 54L53 50L62 44L62 33H72"
          fill="#305054" stroke="#97bab1" stroke-width="1.5"/>
        <path d="M28 65L38 57L44 59L40 78L24 83L24 74Z M23 85L39 80L34 97L21 102Z" fill="url(#metal)" stroke="#789d98"/>
        <path d="M29 65L39 62M25 77L35 73M27 93L35 86M21 106L32 110L29 117L17 114" stroke="#93b6b0"/>
        <path d="M17 113L33 119L27 141L13 138Z" fill="#1f3b41" stroke="#87b9ad"/>
        <path d="M20 119L29 122L25 133L16 131Z M12 147L24 150L23 156L10 154Z" fill="#537774"/>
        <path d="M21 157L16 163L15 171M12 159V168" stroke="#8badab"/>
        <!-- Tactical trousers, knee pad, shin guard and boot -->
        <path d="M72 146L48 142L44 154L41 178L40 202L37 212L38 229L36 245L39 276L34 286L27 293L26 300L50 299L54 296L54 277L58 260L61 231L65 202L72 167"
          stroke="#95b5b0" stroke-width="1.5" fill="#304e51"/>
        <path d="M42 161L67 172L62 201L41 197Z M38 238L58 240L53 272L40 275Z" fill="url(#metal)" stroke="#729893"/>
        <path d="M46 167L55 170L52 189L41 187M66 175L59 186L63 191M42 204L58 200L52 208M42 244L48 264L53 246M41 278L52 276M39 282L50 280M36 286L49 285" stroke="#86a9a1"/>
        <path d="M37 212L53 208L61 217L58 231L48 235L38 228Z M39 271L54 269L53 276L39 278Z M28 292L38 288L52 290L51 296L26 298Z"
          fill="#223c42" stroke="#9fbfba"/>
        <path d="M40 216L52 213L56 219L53 229L44 229L40 226Z" fill="#5b807b"/>
      </g>
    </defs>
    <g stroke="#84a7a1" stroke-linejoin="round">
      <use href="#half"/><use href="#half" transform="translate(144) scale(-1 1)"/>
      <path d="M58 14L64 8L73 6L85 10L89 20L86 33L79 43L72 46L64 43L58 35L55 20Z" fill="#49706d"/>
      <path d="M54 25L55 12L61 6L70 3L81 5L88 10L90 23L85 19L80 14L76 18L66 16L58 23L58 28Z" fill="#263f45"/>
      <path d="M58 23L69 21L73 25L78 21L86 23L84 30L74 29L68 30L60 29Z" fill="#183239"/>
      <path d="M62 32L72 29L82 32L78 41L72 44L66 41Z M56 44L68 48L72 54L76 48L88 44L91 52L80 65H63L53 53Z" fill="#244347"/>
      <path d="M56 50L44 54L40 78L44 109L50 129L72 132L94 129L100 109L104 78L100 54L88 50L84 62H60Z" fill="url(#metal)"/>
      <path d="M48 56L55 53L57 68L45 88L41 72ZM96 56L89 53L87 68L99 88L103 72Z" fill="#273f42"/>
      <path d="M57 67H87L97 82L92 100L72 106L52 100L47 82Z" stroke="#a0beb7" fill="#29494b"/>
      <path d="M55 76H89M52 82H92M56 89H88M60 95H84M49 116L72 120L95 116M50 123L72 126L94 123"/>
      <path d="M46 104L58 105V118L46 116ZM62 107H82V119H62ZM86 105L98 104V116L86 118Z" fill="#203c41"/>
      <path d="M47 130H97V142L83 145L72 141L61 145L47 142Z M47 145L66 147L80 146L96 143L89 158L72 168L54 158Z" fill="#253e44"/>
      <path d="M60 131V142M84 131V142M66 132H78V140H66Z M50 151L68 163M94 151L76 163" stroke="#bdd2c7"/>
    </g>
    <path d="M7 2H137V302H7Z" fill="url(#raster)" opacity=".55"/>
  </svg>
</template>
